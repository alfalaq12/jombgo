package balaidesa

import (
	"html/template"
	"net/http"
)

func RenderRakyat(w http.ResponseWriter, data any) {
	tmpl := template.Must(template.ParseFiles("balaidesa/template/rakyat.html"))
	tmpl.Execute(w, data)
}
