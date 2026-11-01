package cli

import (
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
			monitors.Display(cmd.OutOrStdout())

			return nil
		},
	}

	return listCmd
}
