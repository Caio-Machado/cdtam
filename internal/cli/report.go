package cli

import (
	"fmt"
	"os"

	"github.com/caio-machado/cdtam/internal/apperr"
)

func ReportError(err error) {
	if err == nil {
		return
	}
	fmt.Fprintf(os.Stderr, "cdtam: %s\n", apperr.UserMessage(err))
}
