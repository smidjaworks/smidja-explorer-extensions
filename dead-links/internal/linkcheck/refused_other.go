//go:build !windows

package linkcheck

import (
	"errors"
	"syscall"
)

// isRefused is a connection the other side refused (ECONNREFUSED).
func isRefused(err error) bool { return errors.Is(err, syscall.ECONNREFUSED) }
