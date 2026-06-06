package cmd

import (
	"log/slog"

	helper "github.com/ovyon/cli/client"
	"github.com/spf13/cobra"
)

var ovmpInfoCmd = &cobra.Command{
	Use:     "info <device_id>",
	Aliases: []string{"in", "inf", "status"},
	Short:   "Show OVMP device details",
	Long:    `
Shows detailed information about a specific OVMP device including
its status, firmware version, signal strength, and telemetry data.`,
	Example: `
  ha ovmp info socket_01
  ha ovmp status sensor_temp_kitchen`,
	ValidArgsFunction: cobra.NoFileCompletions,
	Args:              cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		slog.Debug("ovmp info", "args", args)

		resp, err := helper.GenericJSONGet("ovmp", "device/"+args[0])
		if err != nil {
			helper.PrintError(err)
			ExitWithError = true
		} else {
			ExitWithError = !helper.ShowJSONResponse(resp)
		}
	},
}

func init() {
	ovmpCmd.AddCommand(ovmpInfoCmd)
}
