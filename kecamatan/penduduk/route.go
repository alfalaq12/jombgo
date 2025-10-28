package penduduk

import "net/http"

func Route() {
	http.HandleFunc("/penduduk", ListRakyat)
	http.HandleFunc("/penduduk/tambah", TambahRakyat)
}
