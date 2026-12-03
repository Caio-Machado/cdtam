//go:build !windows

package capture

import (
	"image"

	"github.com/caio-machado/cdtam/internal/apperr"
)

func CaptureVirtualScreen() (image.Image, error) {
	return nil, apperr.New(apperr.Platform, "capture.CaptureVirtualScreen",
		"screen capture is only supported on Windows")
}

func CaptureMonitor(arg string) (image.Image, error) {
	return nil, apperr.New(apperr.Platform, "capture.CaptureMonitor",
		"screen capture is only supported on Windows")
}
