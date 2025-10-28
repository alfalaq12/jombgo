package penduduk

import (
	"fmt"
	"jombgo/pasar"
	"net/http"
)

type Rakyat struct {
	ID   int    `db:"id"`
	Nama string `db:"nama"`
	Umur int    `db:"umur"`
}

func TambahRakyat(w http.ResponseWriter, r *http.Request) {
	data := Rakyat{Nama: "Orang Baru", Umur: 20}
	if err := pasar.InsertStruct(data); err != nil {
		w.Write([]byte("🚫 Gagal menambah rakyat"))
		return
	}
	w.Write([]byte("✅ Rakyat baru berhasil ditambah!"))
}

func ListRakyat(w http.ResponseWriter, r *http.Request) {
	var semua []Rakyat
	if err := pasar.FindAllStruct(&semua); err != nil {
		w.Write([]byte("🚫 Gagal ambil data"))
		return
	}
	for _, it := range semua {
		fmt.Fprintf(w, "%d - %s (%d tahun)\n", it.ID, it.Nama, it.Umur)
	}
}
