package auth

import (
	"portalnews/config"
	"portalnews/internal/core/domain/entity"
)

type Jwt interface {
	GenerateToken(userId float64) (string, error)
	ValidateToken(tokenString string) (entity.JwtData, error)
}

type Options struct {
	signingKey string
	issuer     string
}

func NewJwt(cfg *config.Config) Jwt {
	opt := new(Options)
	opt.signingKey = cfg.Jwt.SigningKey
	opt.issuer = cfg.Jwt.Issuer
	return opt
}
