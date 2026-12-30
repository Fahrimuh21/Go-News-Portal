package seeds

import (
	"portalnews/internal/core/domain/model"
	"portalnews/lib/conv"

	"github.com/rs/zerolog/log"

	"gorm.io/gorm"
)

//ini akan menjadi demo user untuk aplikasi ini,

// seed untuk membuat user admin di database postgresql, yang akan digunakan untuk login ke aplikasi ini.
func SeedRoles(db *gorm.DB) {
	bytes, err := conv.HashPassword("12345678") //ini akan mengubah password menjadi hash menggunakan bcrypt, agar password tidak tersimpan dalam bentuk plain text di database postgresql.
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to hash password")
	}
	// Seed roles here
	admin := model.User{
		Name:     "Admin",
		Email:    "admin@gmail.com",
		Password: string(bytes), //ini akan menyimpan password yang sudah di hash ke dalam database postgresql.
	}
	if err := db.FirstOrCreate(&admin, model.User{Email: "admin@gmail.com"}).Error; err != nil {
		log.Fatal().Err(err).Msg("Error seeding admin role")
	} else {
		log.Info().Msg("Admin role seeded successfully")
	}
}
