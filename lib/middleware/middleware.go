package middleware

import (
	"portalnews/config"
	"portalnews/internal/adapter/handler/response"
	"portalnews/lib/auth"
	"strings"

	"github.com/gofiber/fiber/v2"
)

type Middleware interface {
	checkToken() fiber.Handler
}

type Options struct {
	// Add any options you want to configure for the middleware
	authJwt auth.Jwt
}

// ini untuk cek token apakah valid atau tidak, jika valid maka akan lanjut ke handler selanjutnya, jika tidak maka akan mengembalikan error.
func (o *Options) checkToken() func(*fiber.Ctx) error {
	return func(c *fiber.Ctx) error {
		var errorResponse response.ErrorResponseDefault
		authHandler := c.Get("Authorization")
		//jika authorization header kosong maka akan mengembalikan error
		if authHandler == "" {
			errorResponse.Meta.Status = false
			errorResponse.Meta.Message = "Authorization header is missing"
			return c.Status(fiber.StatusUnauthorized).JSON(errorResponse)
		}

		//ini untuk split token yaitu Bearer token, jika tidak ada Bearer maka akan mengembalikan error
		token := strings.Split(authHandler, "Bearer ") //ini untuk ambil token dari header authorization

		//ini untuk dapatkan claims yaitu data dari token, jika token valid maka akan mengembalikan claims
		claims, err := o.authJwt.VerifyAccessToken(token[1])
		if err != nil {
			errorResponse.Meta.Status = false
			errorResponse.Meta.Message = "Invalid or expired token"
			return c.Status(fiber.StatusUnauthorized).JSON(errorResponse)
		}
		c.Locals("user", claims) //ini untuk set claims ke locals, agar bisa diakses di handler selanjutnya
		return c.Next()
	}
}
func NewMiddleware(cfg *config.Config) Middleware {
	opt := new(Options)
	opt.authJwt = auth.NewJwt(cfg)
	return opt
}
