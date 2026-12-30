package handler

import (
	"portalnews/internal/adapter/handler/request"
	"portalnews/internal/adapter/handler/response"
	"portalnews/internal/core/domain/entity"
	"portalnews/internal/core/service"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

var validate = validator.New()

type AuthHandler interface {
	Login(c *fiber.Ctx) error
}

type authHandler struct {
	authService service.AuthService
}

func (a *authHandler) Login(c *fiber.Ctx) error {
	req := request.LoginRequest{}
	resp := response.SuccesAuthResponse{}
	errorResp := response.ErrorResponseDefault{}

	//jika tidak bisa memparsing request login
	if err := c.BodyParser(&req); err != nil {
		log.Error().Err(err).Str("code", "[HANDLER] Login - 1").Msg("failed to parse login request")
		errorResp.Meta.Status = false
		errorResp.Meta.Message = err.Error()

		return c.Status(fiber.StatusBadRequest).JSON(errorResp)
	}

	//jika login request nya ga sama
	if err := validate.Struct(req); err != nil {
		log.Error().Err(err).Str("code", "[HANDLER] Login - 2").Msg("invalid login request")
		errorResp.Meta.Status = false
		errorResp.Meta.Message = err.Error()

		return c.Status(fiber.StatusBadRequest).JSON(errorResp)
	}

	//mapping ke entity
	reqLogin := entity.LoginRequest{
		Email:    req.Email,
		Password: req.Password,
	}

	//pengecekan kembali apakah valid
	result, err := a.authService.GetUserByEmail(c.Context(), reqLogin)
	if err != nil {
		log.Error().Err(err).Str("code", "[HANDLER] Login - 3").Msg("login failed")
		errorResp.Meta.Status = false
		errorResp.Meta.Message = err.Error()
		if err.Error() == "invalid email or password" {
			return c.Status(fiber.StatusUnauthorized).JSON(errorResp)
		}
		return c.Status(fiber.StatusBadRequest).JSON(errorResp)
	}

	//ini ketika succes
	resp.Meta.Status = true
	resp.Meta.Message = "Login successful"
	resp.AccessToken = result.AccessToken
	resp.ExpiresAt = result.ExpiresAt.Unix()

	return c.Status(fiber.StatusOK).JSON(resp)
}

func NewAuthHandler(authService service.AuthService) AuthHandler {
	return &authHandler{authService: authService}
}
