package capture

import (
	"github.com/caio-machado/cdtam/internal/apperr"
	pltcapture "github.com/caio-machado/cdtam/internal/platform/capture"
)

type CaptureTarget interface {
	Capture() (Screenshot, error)
}

type VirtualScreen struct{}

func (vs *VirtualScreen) Capture() (Screenshot, error) {
	capture, err := pltcapture.CaptureVirtualScreen()
	if err != nil {
		return Screenshot{}, apperr.Wrap(apperr.Platform, "capture.VirtualScreen.Capture", err)
	}

	screenshot := NewScreenshot(capture)
	if !screenshot.Valid() {
		return Screenshot{}, apperr.New(apperr.Platform, "capture.VirtualScreen.Capture", "failed to capture virtual screen")
	}

	return screenshot, nil
}

func NewVirtualScreen() *VirtualScreen {
	return &VirtualScreen{}
}

type Monitor struct {
	Identifier string
}

func (m *Monitor) Capture() (Screenshot, error) {
	capture, err := pltcapture.CaptureMonitor(m.Identifier)
	if err != nil {
		return Screenshot{}, apperr.Wrap(apperr.Platform, "capture.Monitor.Capture", err)
	}

	screenshot := NewScreenshot(capture)
	if !screenshot.Valid() {
		return Screenshot{}, apperr.Newf(apperr.Platform, "capture.Monitor.Capture", "failed to capture monitor %s", m.Identifier)
	}

	return screenshot, nil
}

func NewMonitor(id string) *Monitor {
	return &Monitor{Identifier: id}
}
