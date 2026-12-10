package linkcheck

import (
	"errors"
	"syscall"
)

// wsaeConnRefused is Winsock's WSAECONNREFUSED.
const wsaeConnRefused syscall.Errno = 10061

// isRefused is a connection the other side refused.
func isRefused(err error) bool {
	return errors.Is(err, wsaeConnRefused) || errors.Is(err, syscall.ECONNREFUSED)
}
