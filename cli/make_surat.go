package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"
)

var suratCmd = &cobra.Command{
	Use:   "make surat [nama]",
	Short: "Buat surat migrasi SQL baru",
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) < 1 {
			fmt.Println("Usage: jombgo make surat <nama>")
			return
		}
		nama := args[0]
		timestamp := time.Now().Format("20060102_150405")
		filename := fmt.Sprintf("%s_%s.sql", timestamp, nama)
		path := filepath.Join("migrasi", filename)

		_ = os.MkdirAll("migrasi", os.ModePerm)
		content := fmt.Sprintf("-- Surat migrasi JombGo\n-- Buat tabel untuk: %s\n\nCREATE TABLE %s (\n    id SERIAL PRIMARY KEY,\n    nama VARCHAR(100)\n);\n", nama, nama)
		_ = os.WriteFile(path, []byte(content), 0644)
		fmt.Printf("📜 Surat migrasi dibuat: %s\n", path)
	},
}

func init() {
	// already added in root.go init() earlier
}
