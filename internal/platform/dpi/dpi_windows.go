package dpi

import (
	"github.com/caio-machado/cdtam/internal/apperr"
	"github.com/caio-machado/cdtam/internal/sys/win32"
)

// EnablePerMonitorV2 opts the process into Per-Monitor V2 DPI awareness.
// It must be called before any window or device context is created.
// Requires Windows 10 version 1703 or later.
func Enable() error {
	if err := win32.SetProcessDpiAwarenessContext(win32.DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2); err != nil {
		return apperr.Wrap(apperr.Platform, "set process dpi awareness context", err)
	}
	return nil
}
