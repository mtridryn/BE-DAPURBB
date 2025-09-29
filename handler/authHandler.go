package handler

import (
	"time"

	"be-dapurbundabahagia/repository"
	"be-dapurbundabahagia/utils"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type AuthHandler struct {
	DB        *gorm.DB
	UserRepo  *repository.UserRepository
	JWTSecret string
}

func NewAuthHandler(db *gorm.DB, ur *repository.UserRepository, jwt string) *AuthHandler {
	return &AuthHandler{DB: db, UserRepo: ur, JWTSecret: jwt}
}

type loginReq struct {
	Email string `json:"email"`
	Pass  string `json:"password"`
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req loginReq
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	u, err := h.UserRepo.GetByEmail(req.Email)
	if err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "invalid credentials"})
	}

	if !utils.CheckPassword(u.PasswordHash, req.Pass) {
		return c.Status(401).JSON(fiber.Map{"error": "invalid credentials"})
	}

	// TODO: generate JWT token (omitted for brevity) - return dummy token and role
	token := "dummy.jwt.token"
	return c.JSON(fiber.Map{"token": token, "role": u.Role, "name": u.Name, "expires_at": time.Now().Add(time.Hour * 8)})
}
