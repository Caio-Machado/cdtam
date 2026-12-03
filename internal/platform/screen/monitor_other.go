//go:build !windows

package screen

import "github.com/caio-machado/cdtam/internal/apperr"

func ListMonitors() (Monitors, error) {
	return nil, apperr.New(apperr.Platform, "screen.ListMonitors",
		"monitor enumeration is only supported on Windows")
}
