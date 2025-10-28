package pasar

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func Connect() {
	host := os.Getenv("DB_HOST")
	user := os.Getenv("DB_USER")
	pass := os.Getenv("DB_PASS")
	name := os.Getenv("DB_NAME")
	port := os.Getenv("DB_PORT")

	if host == "" {
		host = "localhost"
		user = "postgres"
		pass = "root"
		name = "jombgo_db"
		port = "5432"
	}

	connStr := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		host, user, pass, name, port)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("❌ Gagal konek database:", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatal("🚫 Database tidak merespons:", err)
	}

	DB = db
	fmt.Println("🔌 Tersambung ke Pasar Data JombGo!")
}
