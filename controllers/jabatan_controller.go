package controllers

import (
	"belajar-backend/config"
	"belajar-backend/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// 1. READ ALL (Menampilkan semua data)
func Index(c *gin.Context) {
	var jabatans []models.Jabatan
	config.DB.Find(&jabatans)
	c.JSON(http.StatusOK, gin.H{"data": jabatans})
}

// 2. CREATE (Menambah data baru)
func Create(c *gin.Context) {
	var input models.Jabatan
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	config.DB.Create(&input)
	c.JSON(http.StatusOK, gin.H{"message": "Berhasil tambah data", "data": input})
}

// 3. SHOW (Menampilkan satu data berdasarkan ID)
func Show(c *gin.Context) {
	var jabatan models.Jabatan
	id := c.Param("id") // mengambil ID dari URL

	if err := config.DB.First(&jabatan, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": jabatan})
}

// 4. UPDATE (Mengubah data berdasarkan ID)
func Update(c *gin.Context) {
	var jabatan models.Jabatan
	id := c.Param("id")

	if err := config.DB.First(&jabatan, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan"})
		return
	}

	var input models.Jabatan
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	config.DB.Model(&jabatan).Updates(input)
	c.JSON(http.StatusOK, gin.H{"message": "Data berhasil diperbarui", "data": jabatan})
}

// 5. DELETE (Menghapus data berdasarkan ID)
func Delete(c *gin.Context) {
	var jabatan models.Jabatan
	id := c.Param("id")

	if err := config.DB.First(&jabatan, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Data tidak ditemukan"})
		return
	}

	config.DB.Delete(&jabatan)
	c.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}