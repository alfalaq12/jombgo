package bupati

import (
	"fmt"
	"jombgo/kyai"
	"jombgo/pasar"
	"log"
	"net/http"
)

type Bupati struct {
	port string
}

func NewBupati() *Bupati {
	return &Bupati{
		port: LoadConfig().Port,
	}
}

func (b *Bupati) Jalan() {
	LoadEnv()
	kyai.DoaPembuka()
	pasar.Connect()

	handler := kyai.LoggerMiddleware(http.DefaultServeMux)
	fmt.Printf("🚦 JombGo Server jalan di port %s...\n", b.port)
	log.Fatal(http.ListenAndServe(":"+b.port, handler))
}
