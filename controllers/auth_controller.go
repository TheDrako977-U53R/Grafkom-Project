package controllers

import (
	"med_schedule/config"
	"med_schedule/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// ShowLoginPage
func ShowLoginPage(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", nil)
}

// Struct input yang bersih, hanya untuk otentikasi
type AuthInput struct {
    Username string `json:"username" binding:"required"`
    UID      string `json:"uid" binding:"required"` 
}

// Login menggunakan Username dan UID
func Login(c *gin.Context) {
	var input AuthInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Input login tidak valid", "details": err.Error()})
		return
	}

	var user models.User
	// Cari pengguna di database di mana username DAN uid cocok
	if err := config.DB.Where("username = ? AND uid = ?", input.Username, input.UID).First(&user).Error; err != nil {
		// Jika pengguna tidak ditemukan atau kombinasi salah
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Username atau UID salah. Akses ditolak."})
		return
	}

	// Login berhasil
	userDTO := models.UserDTO{
        UID: user.UID,
        Username: user.Username, 
        Role: user.Role,
    }

	c.JSON(http.StatusOK, gin.H{"message": "Login berhasil", "user": userDTO})
}

// Struct input untuk Registrasi
type RegisterInput struct {
    Username string `json:"username" binding:"required"`
    UID      string `json:"uid" binding:"required"` 
    Role     string `json:"role" binding:"required"` 
}

// Registrasi pengguna baru
func Register(c *gin.Context) {
    var regInput RegisterInput
	if err := c.ShouldBindJSON(&regInput); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Input registrasi tidak valid", "details": err.Error()})
		return
	}

	user := models.User{
		Username: regInput.Username,
        UID:      regInput.UID, 
		Role:     regInput.Role,
	}

	if err := config.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat pengguna. Username atau UID mungkin sudah digunakan.", "details": err.Error()})
		return
	}

	userDTO := models.UserDTO{
        UID: user.UID,
        Username: user.Username, 
        Role: user.Role,
    }

	c.JSON(http.StatusOK, gin.H{"message": "Registrasi berhasil", "user": userDTO})
}