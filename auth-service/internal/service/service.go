package service

import (
	"auth-service/internal/dto"
	"auth-service/internal/storage/models"
	"auth-service/internal/storage/postgresql"
	"auth-service/pkg/jwt"
	"auth-service/pkg/validator"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

type Service interface {
	Register(*fiber.Ctx) error
	Login(*fiber.Ctx) error
	Refresh(*fiber.Ctx) error
}

type service struct {
	log  *zap.SugaredLogger
	repo postgresql.Repository
	jwt  *jwt.JWTManager
}

func NewService(logger *zap.SugaredLogger, repo postgresql.Repository, jwt *jwt.JWTManager) Service {
	return &service{
		log:  logger,
		repo: repo,
		jwt:  jwt,
	}
}

// @Summary Register new user
// @Description Register user with username and password
// @Tags auth
// @Accept json
// @Produce json
// @Param request body AuthRequest true "User registration"
// @Success 200 {object} dto.Response
// @Failure 400 {object} dto.Response
// @Router /v1/auth/register [post]
func (s *service) Register(ctx *fiber.Ctx) error {
	var req AuthRequest

	if err := ctx.BodyParser(&req); err != nil {
		s.log.Error("Failed to parse body", zap.Error(err))
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	if vErr := validator.Validate(ctx.Context(), req); vErr != nil {
		s.log.Error("Failed to validate body", zap.Error(vErr))
		return fiber.NewError(fiber.StatusBadRequest, vErr.Error())
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		s.log.Error("Failed to hash password", zap.Error(err))
		return fiber.NewError(fiber.StatusInternalServerError, "failed to hash password")
	}

	user := models.User{
		Username: req.Username,
		HashPass: string(hashedPassword),
	}

	userId, err := s.repo.CreateUser(ctx.Context(), user)
	if err != nil {
		s.log.Error("Failed to create user", zap.Error(err))
		return fiber.NewError(fiber.StatusInternalServerError, "failed to create user")
	}

	access, err := s.jwt.GenerateToken(userId, 15*time.Minute)
	if err != nil {
		s.log.Error("Failed to generate token", zap.Error(err))
		return fiber.NewError(fiber.StatusInternalServerError, "failed to generate access token")
	}

	refresh, err := s.jwt.GenerateToken(userId, 7*24*time.Hour)
	if err != nil {
		s.log.Error("Failed to generate refresh token", zap.Error(err))
		return fiber.NewError(fiber.StatusInternalServerError, "failed to generate refresh token")
	}

	token := models.RefreshTokens{
		UserID:    userId,
		Token:     refresh,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
	}

	err = s.repo.SaveRefreshToken(ctx.Context(), token)
	if err != nil {
		s.log.Error("Failed to save refresh token", zap.Error(err))
		return fiber.NewError(fiber.StatusInternalServerError, "failed to save refresh token")
	}

	response := dto.Response{
		Status: "success",
		Data: fiber.Map{
			"user_id":       userId,
			"access_token":  access,
			"refresh_token": refresh,
		},
	}

	return ctx.Status(fiber.StatusOK).JSON(response)
}

// @Summary Login user
// @Description Login user with username and password
// @Tags auth
// @Accept json
// @Produce json
// @Param request body AuthRequest true "User login"
// @Success 200 {object} dto.Response
// @Failure 400 {object} dto.Response
// @Router /v1/auth/login [post]
func (s *service) Login(ctx *fiber.Ctx) error {
	var req AuthRequest
	if err := ctx.BodyParser(&req); err != nil {
		s.log.Error("Failed to parse body", zap.Error(err))
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	if vErr := validator.Validate(ctx.Context(), req); vErr != nil {
		s.log.Error("Failed to validate body", zap.Error(vErr))
		return fiber.NewError(fiber.StatusBadRequest, vErr.Error())
	}

	user, err := s.repo.GetUser(ctx.Context(), req.Username)
	if err != nil {
		s.log.Error("Failed to get user", zap.Error(err))
		return fiber.NewError(fiber.StatusInternalServerError, "failed to get user")
	}

	if err = bcrypt.CompareHashAndPassword([]byte(user.HashPass), []byte(req.Password)); err != nil {
		s.log.Error("Failed to compare password", zap.Error(err))
		return fiber.NewError(fiber.StatusBadRequest, "invalid password")
	}

	access, err := s.jwt.GenerateToken(user.ID, 15*time.Minute)
	if err != nil {
		s.log.Error("Failed to generate access token", zap.Error(err))
		return fiber.NewError(fiber.StatusInternalServerError, "failed to generate access token")
	}

	refresh, err := s.jwt.GenerateToken(user.ID, 7*24*time.Hour)
	if err != nil {
		s.log.Error("Failed to generate refresh token", zap.Error(err))
		return fiber.NewError(fiber.StatusInternalServerError, "failed to generate refresh token")
	}

	token := models.RefreshTokens{
		UserID:    user.ID,
		Token:     refresh,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
	}

	err = s.repo.SaveRefreshToken(ctx.Context(), token)
	if err != nil {
		s.log.Error("Failed to save refresh token", zap.Error(err))
		return fiber.NewError(fiber.StatusInternalServerError, "failed to save refresh token")
	}

	response := dto.Response{
		Status: "success",
		Data: fiber.Map{
			"user_id":       user.ID,
			"access_token":  access,
			"refresh_token": refresh,
		},
	}

	return ctx.Status(fiber.StatusOK).JSON(response)
}

// @Summary Refresh token
// @Description Refresh user token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body RefreshRequest true "Refresh token"
// @Success 200 {object} dto.Response
// @Failure 400 {object} dto.Response
// @Router /v1/auth/refresh [post]
func (s *service) Refresh(ctx *fiber.Ctx) error {
	var req RefreshRequest

	if err := ctx.BodyParser(&req); err != nil {
		s.log.Error("Failed to parse body", zap.Error(err))
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	if vErr := validator.Validate(ctx.Context(), req); vErr != nil {
		s.log.Error("Failed to parse body", zap.Error(vErr))
		return fiber.NewError(fiber.StatusBadRequest, vErr.Error())
	}

	token, err := s.repo.GetRefreshToken(ctx.Context(), req.Token)
	if err != nil {
		s.log.Error("Failed to get refresh token", zap.Error(err))
		return fiber.NewError(fiber.StatusInternalServerError, "failed to get refresh token")
	}

	if time.Now().After(token.ExpiresAt) {
		s.log.Error("Token expired", zap.String("token", token.Token))
		return fiber.NewError(fiber.StatusForbidden, "refresh token is expired")
	}

	userId := token.UserID

	err = s.repo.DeleteRefreshToken(ctx.Context(), token.Token)
	if err != nil {
		s.log.Error("Failed to delete refresh token", zap.Error(err))
		return fiber.NewError(fiber.StatusInternalServerError, "failed to delete old refresh token")
	}

	access, err := s.jwt.GenerateToken(userId, 15*time.Minute)
	if err != nil {
		s.log.Error("Failed to generate access token", zap.Error(err))
		return fiber.NewError(fiber.StatusInternalServerError, "failed to generate access token")
	}

	refresh, err := s.jwt.GenerateToken(userId, 7*24*time.Hour)
	if err != nil {
		s.log.Error("Failed to generate refresh token", zap.Error(err))
		return fiber.NewError(fiber.StatusInternalServerError, "failed to generate refresh token")
	}

	tokenStruct := models.RefreshTokens{
		UserID:    userId,
		Token:     refresh,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
	}

	err = s.repo.SaveRefreshToken(ctx.Context(), tokenStruct)
	if err != nil {
		s.log.Error("Failed to save refresh token", zap.Error(err))
		return fiber.NewError(fiber.StatusInternalServerError, "failed to save refresh token")
	}

	response := dto.Response{
		Status: "success",
		Data: fiber.Map{
			"access_token":  access,
			"refresh_token": refresh,
		},
	}

	return ctx.Status(fiber.StatusOK).JSON(response)
}
