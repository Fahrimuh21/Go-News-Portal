package app

import (
	"portalnews/config"
	"portalnews/lib/auth"
	"portalnews/lib/middleware"
	"portalnews/lib/pagination"

	"github.com/rs/zerolog/log"
)

//inisialisasi dari aplikasi untuk menjalankan server

func RunServer() {
	cfg := config.NewConfig()
	_, err := cfg.ConnectionPostgres()
	if err != nil {
		log.Fatal().Msgf("Error Connecting to database : %v", err)
		return
	}
	//cloudflare r2
	if cfg.R2.Endpoint != "" || cfg.R2.AccountId != "" || cfg.R2.ApiKey != "" || cfg.R2.ApiSecret != "" {
		_, err = cfg.NewR2Client()
		if err != nil {
			log.Fatal().Err(err).Msg("Error configuring Cloudflare R2")
			return
		}
	}

	_ = auth.NewJwt(cfg)
	_ = middleware.NewMiddleware(cfg)
	_ = pagination.NewPagination()
}
