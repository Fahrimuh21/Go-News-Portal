package config

import (
	"fmt"
	"portalnews/database/seeds"

	"github.com/rs/zerolog/log"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

//ini akan menjadi configurasi dari database postgresql,
//sambungkan dengan env file untuk mendapatkan data configurasi dari database postgresql.

type Postgress struct {
	DB *gorm.DB
}

func (cfg Config) ConnectionPostgres() (*Postgress, error) {
	dbConnString := fmt.Sprintf("postgres://%s:%s@%s:%s/%s",
		cfg.Psql.User,
		cfg.Psql.Password,
		cfg.Psql.Host,
		cfg.Psql.Port,
		cfg.Psql.DBName,
	)
	db, err := gorm.Open(postgres.Open(dbConnString), &gorm.Config{}) //ini akan membuka koneksi ke database postgresql dengan menggunakan gorm dan driver postgres.
	if err != nil {
		log.Error().Err(err).Msg("[ConnectionPostgres-1] Failed to connect to database" + cfg.Psql.Host)
		return nil, err
	}
	sqlDB, err := db.DB() //ini akan mendapatkan koneksi sql dari gorm, yang akan digunakan untuk mengatur jumlah koneksi yang dibuka ke database postgresql.
	//sqlDB adlah datasbae sql dari gorm, yang akan digunakan untuk mengatur jumlah koneksi yang dibuka ke database postgresql.
	if err != nil {
		log.Error().Err(err).Msg("[ConnectionPostgres-1] Failed to connect to database")
		return nil, err
	}
	seeds.SeedRoles(db) //ini akan menjalankan fungsi seed roles, yang akan membuat data role admin di database postgresql.

	sqlDB.SetMaxOpenConns(cfg.Psql.DBMaxOpen) //ini akan mengatur jumlah koneksi yang dibuka ke database postgresql, dengan menggunakan value dari env file.
	sqlDB.SetMaxIdleConns(cfg.Psql.DBMaxIdle) //ini akan mengatur jumlah koneksi yang tidak digunakan, dengan menggunakan value dari env file.

	return &Postgress{DB: db}, nil
}
