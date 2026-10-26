package imaging

import (
	"image"
	"image/png"
	"io"

	"github.com/caio-machado/cdtam/internal/apperr"
)

func EncodePNG(w io.Writer, img image.Image) error {
	err := png.Encode(w, img)
	if err != nil {
		return apperr.Wrap(apperr.IO, "imaging.EncodePNG", err)
	}

	return nil
}
