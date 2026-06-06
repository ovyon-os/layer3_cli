package cmd

import (
	"log/slog"

	helper "github.com/ovyon/cli/client"
	"github.com/spf13/cobra"
)

var ovmpPingCmd = &cobra.Command{
	Use:     "ping <device_id>",
	Aliases: []string{"p", "latency"},
	Short:   "Ping an OVMP device to check connectivity",
	Long:    `
Sends a ping to the specified OVMP device and measures round-trip latency.`,
	Example: `
  ha ovmp ping socket_01`,
	ValidArgsFunction: cobra.NoFileCompletions,
	Args:              cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		slog.Debug("ovmp ping", "args", args)

		resp, err := helper.GenericJSONGet("ovmp", "ping/"+args[0])
		if err != nil {
			helper.PrintError(err)
			ExitWithError = true
		} else {
			ExitWithError = !helper.ShowJSONResponse(resp)
		}
	},
}

func init() {
	ovmpCmd.AddCommand(ovmpPingCmd)
}
