package controller

import (
	"context"
	"os"
	"time"

	"short_link/internal/database"
	"short_link/internal/module/auth/model"
	"short_link/internal/module/auth/repository"
	"short_link/internal/pkg/validator"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthController struct {
	userRepo repository.UserRepository
}

type RegisterRequest struct {
	Username string `json:"username" validate:"required,min=3,max=32"`
	Password string `json:"password" validate:"required,min=8,max=128"`
}

type LoginRequest struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
}

type AuthResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
	Token   string `json:"token,omitempty"`
}

type UserResponse struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
}

func NewAuthController() *AuthController {
	return &AuthController{
		userRepo: repository.NewUserRepository(database.GetDB()),
	}
}

func (ac *AuthController) RegisterController(c fiber.Ctx) error {
	var req RegisterRequest

	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(AuthResponse{
			Success: false,
			Message: "Invalid request format",
		})
	}

	if err := validator.Validate.Struct(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(AuthResponse{
			Success: false,
			Message: "Validation failed: " + err.Error(),
		})
	}

	ctx := context.Background()

	exists, err := ac.userRepo.ExistsByUsername(ctx, req.Username)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(AuthResponse{
			Success: false,
			Message: "Internal server error",
		})
	}

	if exists {
		return c.Status(fiber.StatusConflict).JSON(AuthResponse{
			Success: false,
			Message: "Username already exists",
		})
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(AuthResponse{
			Success: false,
			Message: "Failed to process password",
		})
	}

	user := &model.User{
		Username: req.Username,
		Password: string(hashedPassword),
	}

	if err := ac.userRepo.Create(ctx, user); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(AuthResponse{
			Success: false,
			Message: "Failed to create user",
		})
	}

	token, err := generateJWT(user.ID, user.Username)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(AuthResponse{
			Success: false,
			Message: "Failed to generate token",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(AuthResponse{
		Success: true,
		Message: "User registered successfully",
		Data: UserResponse{
			ID:       user.ID,
			Username: user.Username,
		},
		Token: token,
	})
}

func (ac *AuthController) LoginController(c fiber.Ctx) error {
	var req LoginRequest

	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(AuthResponse{
			Success: false,
			Message: "Invalid request format",
		})
	}

	if err := validator.Validate.Struct(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(AuthResponse{
			Success: false,
			Message: "Validation failed: " + err.Error(),
		})
	}

	ctx := context.Background()

	user, err := ac.userRepo.GetByUsername(ctx, req.Username)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(AuthResponse{
			Success: false,
			Message: "Invalid credentials",
		})
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(AuthResponse{
			Success: false,
			Message: "Invalid credentials",
		})
	}

	token, err := generateJWT(user.ID, user.Username)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(AuthResponse{
			Success: false,
			Message: "Failed to generate token",
		})
	}

	return c.JSON(AuthResponse{
		Success: true,
		Message: "Login successful",
		Data: UserResponse{
			ID:       user.ID,
			Username: user.Username,
		},
		Token: token,
	})
}

func (ac *AuthController) GetProfileController(c fiber.Ctx) error {
	userID := c.Locals("userID").(uint)

	ctx := context.Background()
	user, err := ac.userRepo.GetByID(ctx, userID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(AuthResponse{
			Success: false,
			Message: "User not found",
		})
	}

	return c.JSON(AuthResponse{
		Success: true,
		Message: "Profile retrieved successfully",
		Data: UserResponse{
			ID:       user.ID,
			Username: user.Username,
		},
	})
}

func generateJWT(userID uint, username string) (string, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "your-secret-key"
	}

	claims := jwt.MapClaims{
		"user_id":  userID,
		"username": username,
		"exp":      time.Now().Add(time.Hour * 24 * 7).Unix(),
		"iat":      time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}
