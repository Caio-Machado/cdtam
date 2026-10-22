package main

import (
	"os"

	"github.com/caio-machado/cdtam/internal/cli"
	"github.com/caio-machado/cdtam/internal/platform/dpi"
)

func main() {
	if err := dpi.Enable(); err != nil {
		cli.ReportError(err)
		os.Exit(1)
	}

	rootCmd := cli.NewRootCmd()
	if err := rootCmd.Execute(); err != nil {
		cli.ReportError(err)
		os.Exit(1)
	}
}
