package cmd

import (
	"log/slog"

	helper "github.com/ovyon/cli/client"
	"github.com/spf13/cobra"
)

var clusterListCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls", "peers"},
	Short:   "List cluster peers",
	Long:    `
Lists all OVYON Hubs in the cluster with their health status, firmware version, and connected devices count.`,
	Example: `
  ha cluster list`,
	ValidArgsFunction: cobra.NoFileCompletions,
	Args:              cobra.NoArgs,
	Run: func(cmd *cobra.Command, args []string) {
		slog.Debug("cluster list", "args", args)

		resp, err := helper.GenericJSONGet("cluster", "peers")
		if err != nil {
			helper.PrintError(err)
			ExitWithError = true
		} else {
			ExitWithError = !helper.ShowJSONResponse(resp)
		}
	},
}

func init() {
	clusterCmd.AddCommand(clusterListCmd)
}
