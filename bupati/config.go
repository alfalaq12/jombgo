package bupati

import "os"

type Config struct {
	Port string
}

// Fungsi untuk memuat konfigurasi dari environment
func LoadConfig() Config {
	port := os.Getenv("JOMBGO_PORT")
	if port == "" {
		port = "8080"
	}
	return Config{Port: port}
}
