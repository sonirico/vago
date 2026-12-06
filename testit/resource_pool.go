package testit

import (
	"errors"
	"fmt"
	"github.com/sonirico/vago/lol"
	"strings"
	"time"

	"github.com/ory/dockertest/v3"

	"github.com/ory/dockertest/v3/docker"
)

type Pool struct {
	dockerhost string
	exp        time.Duration
	pool       *dockertest.Pool
	resource   []*dockertest.Resource
	network    *docker.Network
	log        lol.Logger
}

type (
	RetryOp     func() error
	RetryFunc   func(dockerhost string, resource *dockertest.Resource) RetryOp
	RebindFunc  func(options *dockertest.RunOptions) error
	MigrateFunc func(dockerhost string, resource *dockertest.Resource) error
	SetEnvFunc  func(dockerhost string, resource *dockertest.Resource)
)

type Resource struct {
	RunOptions *dockertest.RunOptions
	HostConfig *docker.HostConfig
	// RebindFunc writes other host ports into the options. A resource that
	// picks its host ports before Docker binds them sets it: when Docker
	// answers that one is taken, the pool calls it and runs the resource
	// again. Optional.
	RebindFunc  RebindFunc
	RetryFunc   RetryFunc
	MigrateFunc MigrateFunc
	SetEnvFunc  SetEnvFunc
	// Persist keeps the container after Expire's deadline and across stops,
	// so tests can restart it; Pool.Down still purges it.
	Persist bool
}

func NewPool(dockerhost string, log lol.Logger) (res *Pool, err error) {
	// uses a sensible default on windows (tcp/http) and linux/osx (socket)
	pool, err := dockertest.NewPool("")
	if err != nil {
		return nil, fmt.Errorf("could not construct pool: %w", err)
	}

	err = pool.Client.Ping()
	if err != nil {
		return nil, fmt.Errorf("could not connect to docker: %w", err)
	}

	network, err := pool.Client.CreateNetwork(docker.CreateNetworkOptions{
		Labels: map[string]string{"it_test": "true"},
		Name:   "integration_test_network",
	})
	if err != nil {
		return nil, fmt.Errorf("could not create a docker network: %w", err)
	}

	if dockerhost == "" {
		dockerhost = "localhost"
	}

	res = &Pool{
		dockerhost: dockerhost,
		pool:       pool,
		network:    network,
		exp:        300 * time.Second,
		log:        log,
	}

	return res, nil
}

func (s *Pool) Down() {
	s.log.Info().Msg("resource down")

	for _, resource := range s.resource {
		if resource == nil {
			continue
		}

		s.log.Info().Msgf("stopping resource: %s", resource.Container.Name)

		// You can't defer this because os.Exit doesn't care for defer
		if err := s.pool.Purge(resource); err != nil {
			s.log.Error().Msgf("could not purge resource: %s", err)
		}
	}

	networks, err := s.pool.Client.ListNetworks()
	if err != nil {
		s.log.Error().Msgf("could not list networks: %s", err)
		return
	}

	toDelete := make([]docker.Network, 0, len(networks))
	for _, network := range networks {
		if network.Labels["it_test"] == "true" {
			toDelete = append(toDelete, network)
		}
	}

	s.log.Info().Msgf("networks to delete: %v", toDelete)

	for _, network := range toDelete {
		if err := s.pool.Client.RemoveNetwork(network.ID); err != nil {
			s.log.Error().Msgf("could not remove %s network: %s", network.Name, err)
		}
	}
}

func (s *Pool) Retry(op RetryOp) error {
	s.pool.MaxWait = 120 * time.Second
	return s.pool.Retry(op)
}

func (s *Pool) run(
	options *dockertest.RunOptions,
	host *docker.HostConfig,
	persist bool,
) (resource *dockertest.Resource, err error) {
	// pulls an image, creates a container based on it and runs it
	resource, err = s.pool.RunWithOptions(
		options,
		func(config *docker.HostConfig) {
			// set AutoRemove to true so that stopped container goes away by itself
			config.AutoRemove = !persist
			config.RestartPolicy = docker.RestartPolicy{Name: "no"}
			if host == nil {
				return
			}
			config.Memory = host.Memory
			config.CPUPeriod = host.CPUPeriod
			config.CPUQuota = host.CPUQuota
			config.Mounts = append(config.Mounts, host.Mounts...)
			config.PublishAllPorts = host.PublishAllPorts
		})
	if err != nil {
		return nil, errors.Join(err, s.removeCreated())
	}

	if !persist {
		if err := resource.Expire(uint(s.exp.Seconds())); err != nil {
			s.log.Error().Msgf("could not set resource expiry: %s", err)
		}
	}
	s.resource = append(s.resource, resource)
	return
}

// removeCreated removes the containers of the network that were created and
// never started. A start that fails leaves one behind, and its name would
// refuse every later run.
func (s *Pool) removeCreated() error {
	containers, err := s.pool.Client.ListContainers(docker.ListContainersOptions{
		All: true,
		Filters: map[string][]string{
			"network": {s.network.ID},
			"status":  {"created"},
		},
	})
	if err != nil {
		return fmt.Errorf("list created containers: %w", err)
	}

	for _, container := range containers {
		err := s.pool.Client.RemoveContainer(docker.RemoveContainerOptions{ID: container.ID})
		if err != nil {
			return fmt.Errorf("remove created container %s: %w", container.ID, err)
		}
	}

	return nil
}

// hostPortTaken reports whether Docker refused to start a container because
// one of its host ports was bound by something else.
func hostPortTaken(err error) bool {
	var dockerErr *docker.Error
	if !errors.As(err, &dockerErr) {
		return false
	}

	return strings.Contains(dockerErr.Message, "port is already allocated") ||
		strings.Contains(dockerErr.Message, "address already in use")
}

func (p *Pool) RunResource(res *Resource) error {
	options := res.RunOptions
	options.NetworkID = p.network.ID
	dtResource, err := p.run(options, res.HostConfig, res.Persist)
	for res.RebindFunc != nil && hostPortTaken(err) {
		if err := res.RebindFunc(options); err != nil {
			return fmt.Errorf("%w: error rebinding resource: %s", err, options.Repository)
		}
		dtResource, err = p.run(options, res.HostConfig, res.Persist)
	}
	if err != nil {
		return fmt.Errorf("%w: error running resource: %s", err, options.Repository)
	}

	if err := p.Retry(res.RetryFunc(p.dockerhost, dtResource)); err != nil {
		return fmt.Errorf("%w: error connecting to resource: %s", err, options.Repository)
	}

	res.SetEnvFunc(p.dockerhost, dtResource)

	if err := res.MigrateFunc(p.dockerhost, dtResource); err != nil {
		p.log.Info().Msgf("error migrating resource: %s", options.Repository)
		p.Down()

		return fmt.Errorf("%w: error initializing resource: %s", err, options.Repository)
	}

	return nil
}
