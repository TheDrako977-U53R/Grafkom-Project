package models

import "github.com/jinzhu/gorm"

// Schedule merepresentasikan jadwal minum obat
type Schedule struct {
    gorm.Model // ID tetap dipertahankan untuk identifikasi setiap jadwal
    
    // PatientUID adalah kunci asing yang merujuk ke kolom UID di tabel users
    PatientUID string `json:"patient_uid"` 
    Patient    User   `gorm:"foreignkey:PatientUID"` // Definisi Foreign Key

    MedicineName string `gorm:"not null" json:"medicine_name"`
    Dosage       string `json:"dosage"`
    Time         string `gorm:"not null" json:"time"` 
    IsTaken      bool   `gorm:"default:false" json:"is_taken"`
}