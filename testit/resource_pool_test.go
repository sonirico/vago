package testit_test

import (
	"fmt"
	"net"
	"testing"

	"github.com/ory/dockertest/v3"
	"github.com/ory/dockertest/v3/docker"
	"github.com/stretchr/testify/require"

	"github.com/sonirico/vago/lol"
	"github.com/sonirico/vago/testit"
)

const testContainerPort = "80/tcp"

func TestNewPool(t *testing.T) {
	t.Run("two pools live at the same time, each on its own network", func(t *testing.T) {
		client := newTestDockerClient(t)
		first, err := testit.NewPool("", lol.NewNoopLogger())
		require.NoError(t, err)
		t.Cleanup(first.Down)

		second, err := testit.NewPool("", lol.NewNoopLogger())

		require.NoError(t, err)
		second.Down()
		require.NoError(t, first.RunResource(newTestResource("testit-outlives-other-pool", newTestHostPort(t))))
		running, err := client.ListContainers(docker.ListContainersOptions{
			Filters: map[string][]string{"name": {"testit-outlives-other-pool"}},
		})
		require.NoError(t, err)
		require.Len(t, running, 1)
	})
}

func TestPoolRunResource(t *testing.T) {
	t.Run("picks another host port when Docker finds the first one taken", func(t *testing.T) {
		client := newTestDockerClient(t)
		pool, err := testit.NewPool("", lol.NewNoopLogger())
		require.NoError(t, err)
		t.Cleanup(pool.Down)
		taken := newTestHostPort(t)
		require.NoError(t, pool.RunResource(newTestResource("testit-holds-port", taken)))
		var bound string
		rebinds := 0
		res := newTestResource("testit-finds-port-taken", taken)
		res.RebindFunc = func(options *dockertest.RunOptions) error {
			rebinds++
			options.PortBindings = newTestPortBindings(newTestHostPort(t))
			return nil
		}
		res.SetEnvFunc = func(dockerhost string, resource *dockertest.Resource) {
			bound = resource.GetPort(testContainerPort)
		}

		err = pool.RunResource(res)

		require.NoError(t, err)
		require.Equal(t, 1, rebinds)
		require.NotEmpty(t, bound)
		require.NotEqual(t, fmt.Sprint(taken), bound)
		neverStarted, err := client.ListContainers(docker.ListContainersOptions{
			All:     true,
			Filters: map[string][]string{"name": {"testit-"}, "status": {"created"}},
		})
		require.NoError(t, err)
		require.Empty(t, neverStarted)
	})
}

func newTestDockerClient(t *testing.T) *docker.Client {
	t.Helper()
	probe, err := dockertest.NewPool("")
	if err != nil || probe.Client.Ping() != nil {
		t.Skipf("docker unavailable: %v", err)
	}
	return probe.Client
}

func newTestHostPort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", ":0")
	require.NoError(t, err)
	port := ln.Addr().(*net.TCPAddr).Port
	require.NoError(t, ln.Close())
	return port
}

func newTestPortBindings(hostPort int) map[docker.Port][]docker.PortBinding {
	return map[docker.Port][]docker.PortBinding{
		testContainerPort: {{HostPort: fmt.Sprintf("%d/tcp", hostPort)}},
	}
}

func newTestResource(name string, hostPort int) *testit.Resource {
	return &testit.Resource{
		RunOptions: &dockertest.RunOptions{
			Repository:   "alpine",
			Tag:          "3.22",
			Name:         name,
			Cmd:          []string{"sleep", "300"},
			ExposedPorts: []string{testContainerPort},
			PortBindings: newTestPortBindings(hostPort),
		},
		RetryFunc: func(dockerhost string, resource *dockertest.Resource) testit.RetryOp {
			return func() error { return nil }
		},
		MigrateFunc: func(dockerhost string, resource *dockertest.Resource) error { return nil },
		SetEnvFunc:  func(dockerhost string, resource *dockertest.Resource) {},
	}
}
