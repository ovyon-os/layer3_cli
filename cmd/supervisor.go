package cmd

import (
	"log/slog"

	"github.com/spf13/cobra"
)

var supervisorCmd = &cobra.Command{
	Use:     "supervisor",
	Aliases: []string{"super", "su"},
	Short:   "Monitor, control and configure the OVYON OS Supervisor",
	Long: `
The OVYON OS Supervisor is the heart of the OVYON OS system.
It manages your OVYON OS Core, Operating System, and all the apps.
It even manages itself! This series of command give you control over the
OVYON OS Supervisor.`,
	Example: `
  ha supervisor reload
  ha supervisor update
  ha supervisor logs`,
}

func init() {
	slog.Debug("Init supervisor")
	rootCmd.AddCommand(supervisorCmd)
}
