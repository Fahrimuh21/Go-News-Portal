package model

import "time"

//ini akan menjadi model dari content yang akan digunakan untuk menyimpan data content dari database,

type Content struct {
	ID          int        `gorm:"id"`
	Title       string     `gorm:"title"`
	Excerpt     string     `gorm:"excerpt"`
	Description string     `gorm:"description"`
	Image       string     `gorm:"image"`
	Tags        string     `gorm:"tags"`
	Status      string     `gorm:"status"`
	CategoryID  int        `gorm:"category_id"`
	CreatedByID int        `gorm:"created_by_id"`
	User        User       `gorm:"foreignKey:CreatedByID;references:ID"`
	Category    Category   `gorm:"foreignKey:CategoryID;references:ID"`
	CreatedAt   time.Time  `gorm:"created_at"`
	UpdatedAt   *time.Time `gorm:"updated_at"`
}
