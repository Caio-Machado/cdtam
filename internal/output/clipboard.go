package output

import (
	"github.com/caio-machado/cdtam/internal/apperr"
	"github.com/caio-machado/cdtam/internal/capture"
	"github.com/caio-machado/cdtam/internal/imaging"
	"github.com/caio-machado/cdtam/internal/platform/clipboard"
)

type ClipboardOutput struct{}

func (c ClipboardOutput) Describe() string {
	return "clipboard"
}

func (c ClipboardOutput) Write(s capture.Screenshot) error {
	b := s.Image.Bounds()
	bgra, err := imaging.NRGBAToBGRA(s.Image)
	if err != nil {
		return apperr.Wrap(apperr.IO, "output.ClipboardOutput.Write", err)
	}

	if err := clipboard.WriteToClipboard(b.Dx(), b.Dy(), bgra); err != nil {
		return err
	}

	return nil
}
