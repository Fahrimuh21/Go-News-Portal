package app

import (
	"context"
	"os"
	"os/signal"
	"portalnews/config"
	"portalnews/internal/adapter/handler"
	"portalnews/internal/adapter/repository"
	"portalnews/internal/core/service"
	"portalnews/lib/auth"
	"portalnews/lib/middleware"
	"portalnews/lib/pagination"
	"syscall"
	"time"

	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

//inisialisasi dari aplikasi untuk menjalankan server

func RunServer() {
	cfg := config.NewConfig() //ini akan menjadi konfigurasi dari aplikasi ini, yang akan digunakan untuk mengatur database postgresql, cloudflare r2, jwt, middleware, dan pagination.
	db, err := cfg.ConnectionPostgres()
	if err != nil {
		log.Fatal("Error Connecting to database")
		return
	}
	//cloudflare r2
	if cfg.R2.Endpoint != "" || cfg.R2.AccountId != "" || cfg.R2.ApiKey != "" || cfg.R2.ApiSecret != "" {
		_, err = cfg.NewR2Client()
		if err != nil {
			log.Fatal("Error configuring Cloudflare R2")
			return
		}
	}

	jwt := auth.NewJwt(cfg)           //ini akan menjadi library untuk mengatur JWT, yang akan digunakan untuk autentikasi dan otorisasi di aplikasi ini.
	_ = middleware.NewMiddleware(cfg) //ini akan menjadi library untuk mengatur middleware, yang akan digunakan untuk mengatur request dan response di aplikasi ini.
	_ = pagination.NewPagination()    //ini akan menjadi library untuk mengatur pagination, yang akan digunakan untuk mengatur jumlah data yang ditampilkan di aplikasi ini.
	//cfg digunakan untuk mengatur konfigurasi dari aplikasi ini, seperti database postgresql, cloudflare r2, jwt, middleware, dan pagination.

	//Repository
	authRepo := repository.NewAuthRepository(db.DB)

	//service
	authService := service.NewAuthService(authRepo, cfg, jwt)

	//Handler
	authHandler := handler.NewAuthHandler(authService)

	//code di bawah untuk
	app := fiber.New()     //inisialisasi fiber
	app.Use(cors.New())    //mengizinkan frontend akses api
	app.Use(recover.New()) //menangkap panic agar ketika aplikasi berjalan tidak ada server yang berenti
	app.Use(logger.New(logger.Config{
		Format: "[${time}] ${ip} ${status} - ${latency} ${method} ${path}\n",
	})) //mencatat http request ke server

	api := app.Group("/api")
	api.Post("/login", authHandler.Login)

	//menjalankan server menggunakan goroutine
	go func() {
		if cfg.App.AppPort == "" {
			cfg.App.AppPort = os.Getenv("APP_PORT") //untuk nyambungin ke port
		}
		err := app.Listen(":" + cfg.App.AppPort) //menjalanakan server
		if err != nil {
			log.Fatal("Error starting server")
		}
	}()

	quit := make(chan os.Signal, 1)      //membuat chanel untuk menerima sinyal
	signal.Notify(quit, os.Interrupt)    //menangkap sinyal interrupt
	signal.Notify(quit, syscall.SIGTERM) //menangkap sinyal sigterm yaitu sinyal penghentian dari so atau deployment

	// Menunggu sinyal penghentian
	<-quit

	//shutdown server
	log.Println("Server shutdown of 5 seconds")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	app.ShutdownWithContext(ctx)
	//ini akan menjadi konfigurasi dari aplikasi ini, yang akan digunakan untuk mengatur database postgresql, cloudflare r2, jwt, middleware, dan pagination.
	//app adalah instance dari fiber, yang akan digunakan untuk menjalankan server.

}
