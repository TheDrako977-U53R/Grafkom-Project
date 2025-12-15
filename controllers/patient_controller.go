package controllers

import (
	"med_schedule/config"
	"med_schedule/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// ShowPatientPage
func ShowPatientPage(c *gin.Context) {
	c.HTML(http.StatusOK, "patient.html", nil)
}

// Pasien mengambil jadwal minum obatnya sendiri (menggunakan PatientUID)
func PatientGetMySchedules(c *gin.Context) {
	// UID Pasien harus didapat dari sesi/token login, tapi kita ambil dari parameter UID untuk demo
	patientUID := c.Param("patient_uid") 

	var schedules []models.Schedule
	// Ambil jadwal yang PatientUID-nya cocok
	config.DB.Where("patient_uid = ?", patientUID).Order("scheduled_time asc").Find(&schedules)

	c.JSON(http.StatusOK, schedules)
}

// Pasien menandai obat sudah diminum (menggunakan Schedule ID, karena Schedule masih punya ID)
func PatientMarkAsTaken(c *gin.Context) {
	scheduleIDStr := c.Param("schedule_id")
	
	var schedule models.Schedule
	// Schedule.ID masih integer, jadi kita gunakan First()
	if config.DB.First(&schedule, scheduleIDStr).Error != nil { 
		c.JSON(http.StatusNotFound, gin.H{"error": "Jadwal tidak ditemukan"})
		return
	}

	// Update status IsTaken menjadi true
	schedule.IsTaken = true
	config.DB.Save(&schedule)

	c.JSON(http.StatusOK, gin.H{"message": "Obat ditandai sudah diminum", "schedule": schedule})
}