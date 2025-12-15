package main

import (
	"med_schedule/config"
	"med_schedule/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Inisialisasi Database
	config.ConnectDatabase()

	// 2. Inisialisasi Router Gin
	r := gin.Default()

	// 3. Muat Template HTML (untuk views/)
	r.LoadHTMLGlob("views/*")

	// 4. Muat File Statis (untuk public/)
	r.Static("/public", "./public")

	// 5. Setup Rute
	routes.SetupRoutes(r)

	// 6. Jalankan Server
	r.Run(":8080") // Berjalan di port 8080
}