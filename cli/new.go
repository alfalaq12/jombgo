package cli

import (
	"fmt"
	"os"
	"strings"
	"text/template"

	"github.com/spf13/cobra"
)

var newCmd = &cobra.Command{
	Use:   "new",
	Short: "Buat kecamatan baru di JombGo",
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) < 2 {
			fmt.Println("❗ Penggunaan: jombgo new kecamatan <nama>")
			return
		}

		entity := args[0]
		name := strings.ToLower(args[1])

		switch entity {
		case "kecamatan":
			createKecamatan(name)
		default:
			fmt.Println("❌ Jenis entity belum didukung.")
		}
	},
}

func createKecamatan(name string) {
	path := fmt.Sprintf("kecamatan/%s", name)
	os.MkdirAll(path, os.ModePerm)

	files := map[string]string{
		"handler.go": handlerTemplate,
		"route.go":   routeTemplate,
		"model.go":   modelTemplate,
	}

	for filename, content := range files {
		filePath := fmt.Sprintf("%s/%s", path, filename)
		tmpl, _ := template.New(filename).Parse(content)
		f, _ := os.Create(filePath)
		tmpl.Execute(f, struct{ Name string }{Name: strings.Title(name)})
		f.Close()
	}

	fmt.Printf("✅ Kecamatan '%s' berhasil dibuat!\n", name)
}

const handlerTemplate = `package {{.Name | ToLower}}

import "net/http"

func Get{{.Name}}(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("📋 Daftar data {{.Name}}"))
}
`

const routeTemplate = `package {{.Name | ToLower}}

import "net/http"

func Route() {
	http.HandleFunc("/{{.Name | ToLower}}", Get{{.Name}})
}
`

const modelTemplate = `package {{.Name | ToLower}}

type {{.Name}} struct {
	ID   int
	Nama string
}
`
