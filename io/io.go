// Package io closes what a program holds on its way out.
package io

import (
	"io"

	"github.com/sonirico/vago/lol"
)

// Close closes c, named name in the log: a failure is only logged.
func Close(c io.Closer, name string, log lol.Logger) {
	if err := c.Close(); err != nil {
		log.Error().Err(err).Str("name", name).Msg("close")
	}
}
