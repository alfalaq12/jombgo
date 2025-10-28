package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"jombgo/bupati"

	"github.com/spf13/cobra"
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Menjalankan server JombGo",
	Run: func(cmd *cobra.Command, args []string) {
		// check for --watch flag from cobra (allow legacy)
		watch, _ := cmd.Flags().GetBool("watch")
		if watch {
			fmt.Println("==> Menjalankan JombGo dengan hot-reload (watch mode)")
			watchAndRun()
			return
		}

		fmt.Println("==> Menjalankan JombGo (normal mode)")
		app := bupati.NewBupati()
		app.InitRouter()
		app.Jalan()
	},
}

func init() {
	// cobra supports flag binding
	serveCmd.Flags().Bool("watch", false, "Enable watch mode (hot reload: rebuild & restart on file change)")
}

// ---- watch & run implementation (simple polling + rebuild + restart)
func watchAndRun() {
	// child binary name
	binName := "jombgo_child"
	buildCmd := func() error {
		fmt.Println("==> Building binary...")
		cmd := exec.Command("go", "build", "-o", binName, "main.go")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		return cmd.Run()
	}

	// start initial build
	if err := buildCmd(); err != nil {
		fmt.Println("Build failed:", err)
		return
	}

	// launch child
	var proc *os.Process
	startChild := func() {
		if proc != nil {
			_ = proc.Kill()
			proc = nil
		}
		c := exec.Command("./"+binName, "serve", "--no-watch") // child runs server no-watch
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
		if err := c.Start(); err != nil {
			fmt.Println("Failed to start child:", err)
		} else {
			proc = c.Process
		}
	}

	startChild()

	// scan files and track modtimes
	last := map[string]time.Time{}
	scanFiles := func() {
		_ = filepath.Walk(".", func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return nil
			}
			if info.IsDir() {
				// skip vendor/.git and bin
				if path == "./.git" || path == "./vendor" {
					return filepath.SkipDir
				}
				return nil
			}
			ext := filepath.Ext(path)
			if ext == ".go" || ext == ".mod" || ext == ".sum" || ext == ".sql" || ext == ".tmpl" {
				last[path] = info.ModTime()
			}
			return nil
		})
	}

	scanFiles()
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		changed := false
		_ = filepath.Walk(".", func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return nil
			}
			if info.IsDir() {
				if path == "./.git" || path == "./vendor" {
					return filepath.SkipDir
				}
				return nil
			}
			ext := filepath.Ext(path)
			if ext == ".go" || ext == ".mod" || ext == ".sum" || ext == ".sql" || ext == ".tmpl" {
				if t, ok := last[path]; !ok || info.ModTime().After(t) {
					changed = true
					last[path] = info.ModTime()
				}
			}
			return nil
		})
		if changed {
			fmt.Println("==> Change detected — rebuilding...")
			if err := buildCmd(); err != nil {
				fmt.Println("Build error:", err)
				continue
			}
			fmt.Println("==> Restarting child process...")
			startChild()
		}
	}
}
