package cli

import (
	"fmt"
	"io/ioutil"
	"jombgo/pasar"
	"log"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var migrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Menjalankan migrasi database (Pasar)",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("🏛️  Menjalankan migrasi Pasar JombGo...")
		pasar.Connect()

		files, err := ioutil.ReadDir("migrasi")
		if err != nil {
			fmt.Println("Tidak ada folder migrasi atau error:", err)
			return
		}
		for _, f := range files {
			if f.IsDir() {
				continue
			}
			path := filepath.Join("migrasi", f.Name())
			runMigration(path)
		}
		fmt.Println("✅ Semua migrasi selesai!")
	},
}

func runMigration(path string) {
	sqlBytes, err := os.ReadFile(path)
	if err != nil {
		log.Printf("⚠️ Tidak bisa baca file %s: %v\n", path, err)
		return
	}
	sql := string(sqlBytes)
	_, err = pasar.DB.Exec(sql)
	if err != nil {
		log.Printf("🚫 Error menjalankan %s: %v\n", path, err)
	} else {
		log.Printf("📜 Berhasil menjalankan migrasi: %s\n", path)
	}
}

func init() {
	// added in root.go
}
