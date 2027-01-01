package cli

import "github.com/spf13/cobra"

var selfUpdateCmd = &cobra.Command{
	Use:   "self-update",
	Short: "Update the UnoSDK CLI to the latest release",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		return updateUnoSDK()
	},
}

func init() {
	rootCmd.AddCommand(selfUpdateCmd)
}
