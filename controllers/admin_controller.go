package controllers

import (
	"fmt" // Diperlukan untuk debugging log
	
	"med_schedule/config"
	"med_schedule/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// ShowAdminPage
func ShowAdminPage(c *gin.Context) {
	c.HTML(http.StatusOK, "admin.html", nil)
}

// ----------------------------------------------------
// Struct Input
// ----------------------------------------------------

// Struct input untuk membuat Pasien baru (hanya Username, UID)
type AdminCreatePatientInput struct {
	Username string `json:"username" binding:"required"`
	UID      string `json:"uid" binding:"required"` 
}

// Struct input untuk membuat Jadwal BARU (Kunci JSON: medication, scheduled_time)
type CreateScheduleInput struct {
	PatientUID    string `json:"patient_uid" binding:"required"` 
	Medication    string `json:"medication" binding:"required"`
	Dosage        string `json:"dosage"`
	ScheduledTime string `json:"scheduled_time" binding:"required"` // Format waktu string dari frontend (e.g., YYYY-MM-DDTHH:MM)
}


// ----------------------------------------------------
// CRUD Pasien
// ----------------------------------------------------

// Admin membuat akun pasien baru
func AdminCreatePatient(c *gin.Context) {
	var input AdminCreatePatientInput
	if err := c.ShouldBindJSON(&input); err != nil {
		fmt.Println("Error Binding Input Pasien:", err.Error())
		c.JSON(http.StatusBadRequest, gin.H{"error": "Input tidak valid", "details": err.Error()})
		return
	}

	patient := models.User{
		Username: input.Username,
		UID:      input.UID,
		Role:     "patient",
	}

	if err := config.DB.Create(&patient).Error; err != nil {
		fmt.Println("Error DB Create Pasien:", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat pasien.", "details": "UID atau Username mungkin sudah ada."})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Pasien berhasil dibuat", "user": models.UserDTO{UID: patient.UID, Username: patient.Username, Role: patient.Role}})
}

// Admin mengambil daftar semua pasien
func AdminGetPatients(c *gin.Context) {
	var patients []models.User
	config.DB.Where("role = ?", "patient").Find(&patients)
	
	patientDTOs := []models.UserDTO{}
	for _, p := range patients {
		patientDTOs = append(patientDTOs, models.UserDTO{UID: p.UID, Username: p.Username, Role: p.Role})
	}

	c.JSON(http.StatusOK, patientDTOs)
}

// Admin menghapus pasien
func AdminDeletePatient(c *gin.Context) {
	uid := c.Param("uid")
	
	// Hapus pengguna (User) berdasarkan UID
	if config.DB.Where("uid = ? AND role = ?", uid, "patient").Delete(&models.User{}).RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Pasien tidak ditemukan"})
		return
	}
	// Hapus jadwal terkait (berdasarkan PatientUID)
	config.DB.Where("patient_uid = ?", uid).Delete(&models.Schedule{})

	c.JSON(http.StatusOK, gin.H{"message": "Pasien dan jadwal terkait berhasil dihapus"})
}


// ----------------------------------------------------
// CRUD Jadwal
// ----------------------------------------------------

// Admin membuat jadwal baru untuk pasien tertentu (menggunakan PatientUID)
func AdminCreateSchedule(c *gin.Context) {
	var input CreateScheduleInput
	if err := c.ShouldBindJSON(&input); err != nil {
		// Log error jika input JSON tidak valid (misal, field required kosong)
		fmt.Println("Error Binding Input Jadwal:", err.Error())
		c.JSON(http.StatusBadRequest, gin.H{"error": "Input jadwal tidak valid", "details": err.Error()})
		return
	}
	
	// Log input yang diterima untuk debugging
	fmt.Printf("Input Jadwal Diterima: PatientUID=%s, Medication=%s, Time=%s\n", input.PatientUID, input.Medication, input.ScheduledTime)


	// Cek apakah PatientUID ada dan role-nya 'patient' (Penting: cek Foreign Key)
	var patient models.User
	if err := config.DB.Where("uid = ? AND role = 'patient'", input.PatientUID).First(&patient).Error; err != nil {
		fmt.Println("Patient UID Tidak Ditemukan:", input.PatientUID)
		c.JSON(http.StatusNotFound, gin.H{"error": "Patient UID tidak valid atau bukan pasien"})
		return
	}

	// Inisialisasi struct Schedule
	schedule := models.Schedule{
		PatientUID:    input.PatientUID, 
		// Kiri: Nama Field di models/schedule.go | Kanan: Nilai dari JSON Input
		MedicineName:  input.Medication,    
		Dosage:        input.Dosage,
		Time:          input.ScheduledTime, // Menggunakan Time di Model (string)
		IsTaken:       false,
	}

	// Simpan ke Database
	if err := config.DB.Create(&schedule).Error; err != nil {
		// Log error jika database menolak (misalnya Foreign Key Error, format waktu salah, dll.)
		fmt.Println("Error DB Create Jadwal:", err.Error())
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal menyimpan jadwal ke DB", "details": err.Error()})
		return
	}
    
    fmt.Println("Jadwal Berhasil Dibuat. ID:", schedule.ID)

	c.JSON(http.StatusOK, schedule)
}

// Admin mengambil semua jadwal untuk pasien tertentu (menggunakan PatientUID)
func AdminGetSchedulesByPatient(c *gin.Context) {
	patientUID := c.Param("patient_uid")
	
	var schedules []models.Schedule
	
	// Filter berdasarkan PatientUID dan urutkan berdasarkan field 'Time'
	if err := config.DB.Where("patient_uid = ?", patientUID).Order("time asc").Find(&schedules).Error; err != nil {
	    // Jika terjadi error saat query (meskipun GORM biasanya mengembalikan slice kosong jika tidak ada data)
	    c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengambil jadwal dari DB", "details": err.Error()})
        return
	}

	c.JSON(http.StatusOK, schedules)
}