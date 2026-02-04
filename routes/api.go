package routes

import (
	"belajar-backend/controllers"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	// Grouping API agar lebih rapi
	v1 := r.Group("/api")
	{
		v1.GET("/jabatan", controllers.Index)         // Ambil semua
		v1.POST("/jabatan", controllers.Create)       // Tambah
		v1.GET("/jabatan/:id", controllers.Show)      // Detail satu data
		v1.PUT("/jabatan/:id", controllers.Update)    // Update data
		v1.DELETE("/jabatan/:id", controllers.Delete) // Hapus data
	}

	return r
}
