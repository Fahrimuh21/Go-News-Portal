package middleware

import (
	"portalnews/config"
	"portalnews/lib/auth"

	"github.com/gofiber/fiber/v2"
)

type Middleware interface {
	checkToken() fiber.Handler
}

type Options struct {
	// Add any options you want to configure for the middleware
	authJwt auth.Jwt
}

func NewMiddleware(cfg *config.Config) Middleware {
	opt := new(Options)
	opt.authJwt = auth.NewJwt(cfg)
	return opt
}
