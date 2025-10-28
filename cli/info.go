package cli

import (
	"fmt"
	"jombgo/internal"

	"github.com/spf13/cobra"
)

var infoCmd = &cobra.Command{
	Use:   "info",
	Short: "Lihat informasi tentang framework JombGo",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("🌾 JombGo Framework %s\n", internal.Version)
		fmt.Println("👑 Dibangun oleh: Bintang")
		fmt.Println("🏛️  Kabupaten Jombang Developer Edition")
		fmt.Println("📦 Fitur: Serve, Generate Kecamatan, Router, Middleware Kyai, CLI Artisan")
	},
}
