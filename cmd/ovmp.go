package cmd

import (
	"github.com/spf13/cobra"
)

var ovmpCmd = &cobra.Command{
	Use:     "ovmp",
	Aliases: []string{"ovmp", "device"},
	Short:   "Manage OVMP devices and message protocol",
	Long:    `
Manage OVMP (OVYON Message Protocol) devices connected to the Hub.
List, inspect, ping, and send commands to IoT devices via QUIC/mTLS.`,
	Example: `
  ha ovmp list
  ha ovmp info <device_id>
  ha ovmp ping <device_id>
  ha ovmp command <device_id> <command>`,
}

func init() {
	rootCmd.AddCommand(ovmpCmd)
}
