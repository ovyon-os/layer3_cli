package cmd

import (
	"log/slog"

	helper "github.com/ovyon/cli/client"
	"github.com/spf13/cobra"
)

var ovmpListCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls", "devices"},
	Short:   "List OVMP devices connected to the Hub",
	Long:    `
Lists all IoT devices connected to the Hub via OVMP (QUIC/Protobuf).
Shows device ID, type, status, firmware version, and last seen.`,
	Example: `
  ha ovmp list`,
	ValidArgsFunction: cobra.NoFileCompletions,
	Args:              cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		slog.Debug("ovmp list", "args", args)

		resp, err := helper.GenericJSONGet("ovmp", "devices")
		if err != nil {
			helper.PrintError(err)
			ExitWithError = true
		} else {
			ExitWithError = !helper.ShowJSONResponse(resp)
		}
	},
}

func init() {
	ovmpCmd.AddCommand(ovmpListCmd)
}
