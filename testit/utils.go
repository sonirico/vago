package testit

import (
	"github.com/sonirico/vago/lol"
	"os"
	"testing"

	"github.com/gkampitakis/go-snaps/snaps"
)

func RunSafe(
	m *testing.M,
	log lol.Logger,
	pool *DockerResourcesPool,
) {
	var v int

	defer func() {
		if err := recover(); err != nil {
			log.Error().Msgf("panic: %v", err)
		}

		snaps.Clean(m)
		pool.Down()
		os.Exit(v)
	}()

	v = m.Run()
}
