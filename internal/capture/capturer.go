package capture

import "github.com/caio-machado/cdtam/internal/apperr"

func Run(target CaptureTarget, outs []Output) error {
	screenshot, err := target.Capture()
	if err != nil {
		return apperr.Wrap(apperr.Usage, "capture run", err)
	}

	for _, out := range outs {
		if err := out.Write(screenshot); err != nil {
			return apperr.Wrap(apperr.Usage, "capture run", err)
		}
	}
	return nil
}
