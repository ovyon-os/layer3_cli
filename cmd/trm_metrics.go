package cmd

import (
	"log/slog"

	helper "github.com/ovyon/cli/client"
	"github.com/spf13/cobra"
)

var trmMetricsCmd = &cobra.Command{
	Use:     "metrics [model_id]",
	Aliases: []string{"stat", "stats"},
	Short:   "Show TRM inference metrics",
	Long:    `
Shows inference performance metrics for TRM models.
With a model ID, shows per-model stats; without, shows aggregate Hub metrics.`,
	Example: `
  ha trm metrics
  ha trm metrics trm-vision-01`,
	ValidArgsFunction: cobra.NoFileCompletions,
	Args:              cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		slog.Debug("trm metrics", "args", args)

		section := "trm"
		command := "metrics"
		if len(args) > 0 {
			command = "metrics/" + args[0]
		}

		resp, err := helper.GenericJSONGet(section, command)
		if err != nil {
			helper.PrintError(err)
			ExitWithError = true
		} else {
			ExitWithError = !helper.ShowJSONResponse(resp)
		}
	},
}

func init() {
	trmCmd.AddCommand(trmMetricsCmd)
}
