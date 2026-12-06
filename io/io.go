// Package io closes what a program holds on its way out.
package io

import "io"

// Logger is what Close logs with.
type Logger interface {
	Errorf(format string, args ...any)
}

// Close closes c, named name in the log: a failure is only logged.
func Close(c io.Closer, name string, log Logger) {
	if err := c.Close(); err != nil {
		log.Errorf("close %s: %s", name, err)
	}
}
