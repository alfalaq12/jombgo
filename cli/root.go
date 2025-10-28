package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "jombgo",
	Short: "JombGo - Kabupaten Jombang Framework",
	Long:  "JombGo framework - modular, lightweight, local vibes.",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(serveCmd)
	rootCmd.AddCommand(infoCmd)
	rootCmd.AddCommand(newCmd)
	rootCmd.AddCommand(migrateCmd)
	rootCmd.AddCommand(suratCmd)
}
