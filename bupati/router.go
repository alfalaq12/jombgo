package bupati

import (
	"fmt"
	"net/http"

	"jombgo/kecamatan/registry"
	"jombgo/kyai"
)

func (b *Bupati) InitRouter() {
	fmt.Println("🛣️  Inisialisasi rute utama JombGo...")

	// Beranda
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("🌾 Selamat datang di Kabupaten JombGo!"))
	})

	// register modules (kecamatan) yang sudah mendaftar di registry
	for _, m := range registry.List() {
		fmt.Printf(" -> Mendaftarkan kecamatan: %s\n", m.Name)
		// each module provides a RegisterRoutes func
		m.RegisterRoutes()
	}

	// contoh route terproteksi
	http.Handle("/rapat", kyai.AuthMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("📜 Rapat internal Bupati & Kyai — akses disetujui!"))
	})))
}
