package cli

import (
	"github.com/caio-machado/cdtam/internal/capture"
	"github.com/caio-machado/cdtam/internal/output"
	"github.com/spf13/cobra"
)

func NewCaptureMonitorCmd(outOpts *output.OutputOpts) *cobra.Command {
	captureMonitorCmd := &cobra.Command{
		Use:   "monitor",
		Short: "capture specific monitor",
		Args:  cobra.ExactArgs(1),
		PreRunE: func(cmd *cobra.Command, args []string) error {
			return validateOutputFlags(cmd, outOpts)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			outputs, err := outOpts.Resolve()
			if err != nil {
				return err
			}

			return capture.Run(capture.NewMonitor(args[0]), outputs)
		},
	}

	return captureMonitorCmd
}
