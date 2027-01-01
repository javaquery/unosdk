package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

var updateCmd = &cobra.Command{
	Use:   "update [sdk]",
	Short: "Update an installed SDK to the latest or selected version",
	Long: `Update an installed SDK. For example:
  unosdk update java --version 21
  unosdk update go
  unosdk update python --version 3.12.1

Use unosdk self-update to update the UnoSDK CLI itself.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		sdkName := args[0]
		version, _ := cmd.Flags().GetString("version")

		fmt.Printf("Updating %s...\n", sdkName)
		if version != "" {
			fmt.Printf("Target version: %s\n", version)
		} else {
			fmt.Println("Target version: latest")
		}

		fmt.Printf("SDK update for %s is not implemented yet.\n", sdkName)
		return nil
	},
}

func init() {
	updateCmd.Flags().String("version", "", "Specific version to update to")
	rootCmd.AddCommand(updateCmd)
}
