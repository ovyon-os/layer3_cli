package cmd

import (
	"log/slog"

	helper "github.com/ovyon/cli/client"
	"github.com/spf13/cobra"
)

var ovmpCommandCmd = &cobra.Command{
	Use:     "command <device_id> <command> [params]",
	Aliases: []string{"cmd", "exec", "send"},
	Short:   "Send a command to an OVMP device",
	Long:    `
Sends a command to an OVMP-connected IoT device.
Example commands: turn_on, turn_off, set_level, lock, unlock, set_temperature

Params are passed as JSON key-value pairs.`,
	Example: `
  ha ovmp command socket_01 turn_on
  ha ovmp command light_living set_level '{"level": 128}'
  ha ovmp cmd thermostat_bedroom set_temperature '{"temp": 22.5}'`,
	ValidArgsFunction: cobra.NoFileCompletions,
	Args:              cobra.RangeArgs(2, 3),
	Run: func(cmd *cobra.Command, args []string) {
		slog.Debug("ovmp command", "args", args)

		body := map[string]any{
			"device_id": args[0],
			"command":   args[1],
		}
		if len(args) > 2 {
			body["params"] = args[2]
		}

		resp, err := helper.GenericJSONPost("ovmp", "command", body)
		if err != nil {
			helper.PrintError(err)
			ExitWithError = true
		} else {
			ExitWithError = !helper.ShowJSONResponse(resp)
		}
	},
}

func init() {
	ovmpCmd.AddCommand(ovmpCommandCmd)
}
