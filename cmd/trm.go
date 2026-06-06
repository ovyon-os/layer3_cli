package cmd

import (
	"github.com/spf13/cobra"
)

var trmCmd = &cobra.Command{
	Use:     "trm",
	Aliases: []string{"trm", "model", "ai"},
	Short:   "Manage TRM (Tiny Reasoning Models)",
	Long:    `
Manage Tiny Reasoning Models running on the Hub.
List active models, inspect inference metrics, deploy/undeploy models.`,
	Example: `
  ha trm list
  ha trm metrics
  ha trm info <model_id>`,
}

func init() {
	rootCmd.AddCommand(trmCmd)
}
