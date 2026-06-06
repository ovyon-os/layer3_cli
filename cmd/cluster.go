package cmd

import (
	"github.com/spf13/cobra"
)

var clusterCmd = &cobra.Command{
	Use:     "cluster",
	Aliases: []string{"cl", "fleet"},
	Short:   "Manage multi-hub cluster",
	Long:    `
Manage a fleet of OVYON Hubs in a cluster.
List peers, sync configs, monitor cluster health.`,
	Example: `
  ha cluster list
  ha cluster status
  ha cluster sync`,
}

func init() {
	rootCmd.AddCommand(clusterCmd)
}
