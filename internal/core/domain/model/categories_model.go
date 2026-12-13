package model

import "time"

//ini akan menjadi model dari kategori yang akan digunakan untuk menyimpan data kategori dari database,

type Category struct {
	ID          int        `gorm:"id"`
	Title       string     `gorm:"title"`
	Slug        string     `gorm:"slug"`
	CreatedByID int        `gorm:"created_by_id"`
	User        User       `gorm:"foreignKey:CreatedByID;references:ID"`
	CreatedAt   time.Time  `gorm:"created_at"`
	UpdatedAt   *time.Time `gorm:"updated_at"`
}
