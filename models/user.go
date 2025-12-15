package models

// User merepresentasikan pengguna (Admin atau Pasien)
type User struct {
	// UID menjadi Kunci Utama (Primary Key) tabel ini
	UID      string `gorm:"primary_key;unique;not null" json:"uid"` 
	Username string `gorm:"unique;not null" json:"username"`
	Role     string `gorm:"not null" json:"role"` // 'admin' atau 'patient'
}

// UserDTO adalah Data Transfer Object untuk respons yang aman
type UserDTO struct {
	UID      string `json:"uid"`
	Username string `json:"username"`
	Role     string `json:"role"`
}