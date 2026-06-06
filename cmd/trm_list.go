package cmd

import (
	"log/slog"

	helper "github.com/ovyon/cli/client"
	"github.com/spf13/cobra"
)

var trmListCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls", "models"},
	Short:   "List active TRMs on the Hub",
	Long:    `
Lists all Tiny Reasoning Models deployed on this Hub.
Shows model ID, specialty (vision, audio, energy, etc.), version, status, and memory.`,
	Example: `
  ha trm list
  ha trm ls`,
	ValidArgsFunction: cobra.NoFileCompletions,
	Args:              cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		slog.Debug("trm list", "args", args)

		resp, err := helper.GenericJSONGet("trm", "list")
		if err != nil {
			helper.PrintError(err)
			ExitWithError = true
		} else {
			ExitWithError = !helper.ShowJSONResponse(resp)
		}
	},
}

func init() {
	trmCmd.AddCommand(trmListCmd)
}
