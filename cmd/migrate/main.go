package main

import (
	"be-kuekuekoe/internal/infra/db"
)

func main() {
	db.ConnectDatabase() // inisialisasi koneksi
	db.Migrate()
}
