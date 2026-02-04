package main

import (
	"belajar-backend/config"
	"belajar-backend/routes"
)

func main() {
	// 1. Koneksi Database
	config.ConnectDatabase()

	// 2. Setup Router
	r := routes.SetupRouter()

	// 3. Jalankan Server
	r.Run(":8080")
}
