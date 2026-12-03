//go:build !windows

package dpi

import "github.com/caio-machado/cdtam/internal/apperr"

func Enable() error {
	return apperr.New(apperr.Platform, "dpi.Enable",
		"DPI awareness is only supported on Windows")
}
