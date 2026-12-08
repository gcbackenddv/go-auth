package handlers

import (
	"go-auth/config"
	"go-auth/models"
	"go-auth/services"
	"go-auth/utils"
	"os"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type RegisterInput struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Password string `json:"password"`
}
type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
type ForgotPasswordInput struct {
	Email string `json:"email"`
}
type ResetPasswordInput struct {
	Token              string `json:"token"`
	NewPassword        string `json:"new_password"`
	ConfirmNewPassword string `json:"confirm_new_password"`
}
type ChangePasswordInput struct {
	Email              string `json:"email"`
	CurrentPassword    string `json:"current_password"`
	NewPassword        string `json:"new_password"`
	ConfirmNewPassword string `json:"confirm_new_password"`
}

// REGISTER HANDLER
func Register(c *fiber.Ctx) error {
	var input RegisterInput

	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid request",
		})
	}

	input.Name = strings.TrimSpace(input.Name)
	input.Email = strings.TrimSpace(input.Email)
	input.Phone = strings.TrimSpace(input.Phone)

	if input.Name == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "Name is required",
		})
	}

	if input.Email == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "Email is required",
		})
	}

	if input.Password == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "Password is required",
		})
	}

	if len(input.Password) < 6 {
		return c.Status(400).JSON(fiber.Map{
			"error": "Password must be at least 6 characters",
		})
	}

	var existingUser models.User

	config.DB.Where("email = ?", input.Email).First(&existingUser)

	if existingUser.ID != 0 {
		return c.Status(400).JSON(fiber.Map{
			"error": "Email already exists",
		})
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(input.Password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Password hashing failed",
		})
	}

	verifyToken := utils.GenerateVerifyToken()

	user := models.User{
		Name:        input.Name,
		Email:       input.Email,
		Phone:       input.Phone,
		Password:    string(hashedPassword),
		IsVerified:  false,
		VerifyToken: verifyToken,
		IsActive:    true,
	}

	if err := config.DB.Create(&user).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to create user",
		})
	}

	go services.SendVerificationEmail(
		user.Email,
		user.VerifyToken,
	)

	return c.Status(201).JSON(fiber.Map{
		"message": "Registration successful",
		"user": fiber.Map{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
			"phone": user.Phone,
		},
	})
}

// LOGIN HANDLER
func Login(c *fiber.Ctx) error {
	var input LoginInput

	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid request",
		})
	}

	var user models.User

	config.DB.Where("email = ?", input.Email).First(&user)

	if user.ID == 0 {
		return c.Status(401).JSON(fiber.Map{
			"error": "Invalid credentials",
		})
	}
	if !user.IsActive {
		return c.Status(403).JSON(fiber.Map{
			"error": "Account has been deactivated",
		})
	}
	if !user.IsVerified {
		return c.Status(403).JSON(fiber.Map{
			"error": "Please verify your email first",
		})
	}

	err := bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(input.Password),
	)

	if err != nil {
		return c.Status(401).JSON(fiber.Map{
			"error": "Invalid credentials",
		})
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	})

	tokenString, err := token.SignedString(
		[]byte(os.Getenv("JWT_SECRET")),
	)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Token generation failed",
		})
	}

	return c.JSON(fiber.Map{
		"token": tokenString,
		"user": fiber.Map{
			"id":          user.ID,
			"name":        user.Name,
			"email":       user.Email,
			"phone":       user.Phone,
			"is_verified": user.IsVerified,
			"is_active":   user.IsActive,
		},
	})

}

func VerifyEmail(c *fiber.Ctx) error {

	token := c.Query("token")

	var user models.User

	config.DB.Where("verify_token = ?", token).First(&user)

	if user.ID == 0 {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid verification token",
		})
	}

	user.IsVerified = true
	user.VerifyToken = ""

	config.DB.Save(&user)

	return c.JSON(fiber.Map{
		"message": "Email verified successfully",
	})
}

// FORGOT PASSWORD HANDLER
func ForgotPassword(c *fiber.Ctx) error {

	var input ForgotPasswordInput

	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid request",
		})
	}

	var user models.User

	config.DB.Where("email = ?", input.Email).First(&user)

	if user.ID == 0 {
		return c.JSON(fiber.Map{
			"message": "If the email exists, a reset link has been sent",
		})
	}

	resetToken := utils.GenerateVerifyToken()

	user.ResetToken = resetToken

	config.DB.Save(&user)

	go services.SendPasswordResetEmail(
		user.Email,
		resetToken,
	)

	return c.JSON(fiber.Map{
		"message": "If the email exists, a reset link has been sent",
	})
}

// RESETPASSWORD HANDLER
func ResetPassword(c *fiber.Ctx) error {

	var input ResetPasswordInput

	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid request",
		})
	}

	var user models.User

	config.DB.Where(
		"reset_token = ?",
		input.Token,
	).First(&user)

	if user.ID == 0 {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid token",
		})
	}

	if input.NewPassword == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "New password is required",
		})
	}

	if input.ConfirmNewPassword == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "Confirm password is required",
		})
	}

	if input.NewPassword != input.ConfirmNewPassword {
		return c.Status(400).JSON(fiber.Map{
			"error": "Passwords do not match",
		})
	}

	if len(input.NewPassword) < 6 {
		return c.Status(400).JSON(fiber.Map{
			"error": "Password must be at least 6 characters",
		})
	}

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(input.NewPassword),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to hash password",
		})
	}

	user.Password = string(hash)
	user.ResetToken = ""

	config.DB.Save(&user)

	return c.JSON(fiber.Map{
		"message": "Password reset successful",
	})
}

// CHANGE PASSWORD HANDLER
func ChangePassword(c *fiber.Ctx) error {

	var input ChangePasswordInput

	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "Invalid request",
		})
	}

	var user models.User

	config.DB.Where("email = ?", input.Email).First(&user)

	if user.ID == 0 {
		return c.Status(404).JSON(fiber.Map{
			"error": "User not found",
		})
	}

	if input.NewPassword == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "New password is required",
		})
	}

	if input.ConfirmNewPassword == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "Confirm password is required",
		})
	}

	if input.NewPassword != input.ConfirmNewPassword {
		return c.Status(400).JSON(fiber.Map{
			"error": "Passwords do not match",
		})
	}

	if len(input.NewPassword) < 6 {
		return c.Status(400).JSON(fiber.Map{
			"error": "Password must be at least 6 characters",
		})
	}

	err := bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(input.CurrentPassword),
	)

	if err != nil {
		return c.Status(401).JSON(fiber.Map{
			"error": "Current password incorrect",
		})
	}

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(input.NewPassword),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "Failed to hash password",
		})
	}

	user.Password = string(hash)

	config.DB.Save(&user)

	return c.JSON(fiber.Map{
		"message": "Password changed successfully",
	})
}


func Logout(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"message": "Logged out successfully",
	})
}