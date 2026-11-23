package capture

import (
	"fmt"
	"strings"

	"github.com/caio-machado/cdtam/internal/apperr"
)

func Run(target CaptureTarget, outs []Output) error {
	screenshot, err := target.Capture()
	if err != nil {
		return err
	}

	var errs []error
	var succeeded []string
	var failed []string

	for _, out := range outs {
		if err := out.Write(screenshot); err != nil {
			errs = append(errs, err)
			failed = append(failed, fmt.Sprintf("%s: %v", out.Describe(), err))
			continue
		}
		succeeded = append(succeeded, out.Describe())
	}

	if len(errs) == 0 {
		return nil
	}

	var parts []string
	if len(succeeded) > 0 {
		parts = append(parts, "succeeded: "+strings.Join(succeeded, ", "))
	}
	parts = append(parts, "failed: "+strings.Join(failed, "; "))

	return apperr.New(apperr.IO, "capture.Run", strings.Join(parts, "; "))
}
