package pasar

import "fmt"

type Rakyat struct {
	ID   int
	Nama string
	Umur int
}

func GetRakyat() []Rakyat {
	rows, err := DB.Query("SELECT id, nama, umur FROM rakyat")
	if err != nil {
		fmt.Println("⚠️ Gagal ambil data rakyat:", err)
		return nil
	}
	defer rows.Close()

	var rakyat []Rakyat
	for rows.Next() {
		var r Rakyat
		rows.Scan(&r.ID, &r.Nama, &r.Umur)
		rakyat = append(rakyat, r)
	}
	return rakyat
}
