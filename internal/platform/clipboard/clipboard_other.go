//go:build !windows

package clipboard

import "github.com/caio-machado/cdtam/internal/apperr"

func WriteToClipboard(width, height int, bgra []byte) error {
	return apperr.New(apperr.Platform, "clipboard.WriteToClipboard",
		"clipboard access is only supported on Windows")
}
