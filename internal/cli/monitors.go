package cli

import (
	"github.com/caio-machado/cdtam/internal/apperr"
	"github.com/caio-machado/cdtam/internal/platform/screen"
	"github.com/spf13/cobra"
)

func NewListCmd() *cobra.Command {
	listCmd := &cobra.Command{
		Use:     "monitors",
		Aliases: []string{"list", "ls"},
		Short:   "List available monitors",
		Long:    "List all detected monitors with their ID, resolution and position.",
		Example: "  cdtam list",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			monitors, err := screen.ListMonitors()
			if err != nil {
				return err
			}
			if err := monitors.Display(cmd.OutOrStdout()); err != nil {
				return apperr.Wrap(apperr.IO, "cli.monitors.Display", err)
			}

			return nil
		},
	}

	return listCmd
}
