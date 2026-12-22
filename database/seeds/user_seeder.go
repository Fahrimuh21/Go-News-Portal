package seeds

import (
	"portalnews/internal/core/domain/model"

	"github.com/rs/zerolog/log"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

//ini akan menjadi demo user untuk aplikasi ini,

// seed untuk membuat user admin di database postgresql, yang akan digunakan untuk login ke aplikasi ini.
func SeedRoles(db *gorm.DB) {
	bytes, err := bcrypt.GenerateFromPassword([]byte("admin123"), 14)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to hash password")
	}
	// Seed roles here
	admin := model.User{
		Name:     "Admin",
		Email:    "admin@mail.com",
		Password: string(bytes), //ini akan menyimpan password yang sudah di hash ke dalam database postgresql.
	}
	if err := db.FirstOrCreate(&admin, model.User{Email: "admin@mail.com"}).Error; err != nil {
		log.Fatal().Err(err).Msg("Error seeding admin role")
	} else {
		log.Info().Msg("Admin role seeded successfully")
	}
}
