package model

import "time"

//ini akan menjadi model dari user yang akan digunakan untuk menyimpan data user dari database,

type User struct {
	ID        int        `gorm:"id"`
	Name      string     `gorm:"name"`
	Email     string     `gorm:"email"`
	Password  string     `gorm:"password"`
	CreatedAt time.Time  `gorm:"created_at"`
	UpdatedAt *time.Time `gorm:"updated_at"`
}
