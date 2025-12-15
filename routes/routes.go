package routes

import (
	"med_schedule/controllers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	r.GET("/", controllers.ShowLoginPage)
	r.GET("/admin", controllers.ShowAdminPage)
	r.GET("/patient", controllers.ShowPatientPage)

	api := r.Group("/api")
	{
		// Autentikasi
		api.POST("/login", controllers.Login)
		api.POST("/register", controllers.Register) // Pastikan Register juga dimodifikasi untuk input UID

		// Rute Admin
		admin := api.Group("/admin")
		{
			// Kelola Pasien (menggunakan UID)
			admin.POST("/patient", controllers.AdminCreatePatient)
			admin.GET("/patients", controllers.AdminGetPatients)
			admin.DELETE("/patient/:uid", controllers.AdminDeletePatient) // <-- Ganti :id menjadi :uid
			
			// Kelola Jadwal (untuk pasien tertentu menggunakan UID)
			admin.POST("/schedule", controllers.AdminCreateSchedule)
			admin.GET("/schedules/:patient_uid", controllers.AdminGetSchedulesByPatient) // <-- Ganti :patient_id menjadi :patient_uid
		}

		// Rute Pasien
		patient := api.Group("/patient")
		{
			patient.GET("/schedules/:patient_uid", controllers.PatientGetMySchedules) // <-- Ganti :patient_id menjadi :patient_uid
			patient.PUT("/schedule/taken/:schedule_id", controllers.PatientMarkAsTaken)
		}
	}
}