package controllers

import (
	"fmt"
	"html"
	"io"
	"log"
	"net/mail"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"cinelog-api/config"
	"cinelog-api/database"
	"cinelog-api/models"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthInput struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type ProfileInput struct {
	Bio       string `json:"bio"`
	AvatarURL string `json:"avatar_url"`
	IsPublic  *bool  `json:"is_public"`
}

var usernameRegex = regexp.MustCompile(`^[a-zA-Z0-9_-]{3,30}$`)

func safeUserResponse(user models.User) fiber.Map {
	return fiber.Map{
		"id":         user.ID,
		"username":   user.Username,
		"email":      user.Email,
		"bio":        user.Bio,
		"avatar_url": user.AvatarURL,
		"is_public":  user.IsPublic,
		"created_at": user.CreatedAt,
		"updated_at": user.UpdatedAt,
	}
}

// Register creates a new user
func Register(c *fiber.Ctx) error {
	var input AuthInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request payload"})
	}

	username := strings.TrimSpace(input.Username)
	email := strings.ToLower(strings.TrimSpace(input.Email))
	password := input.Password

	if username == "" || email == "" || password == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Username, email, and password are required"})
	}

	if !usernameRegex.MatchString(username) {
		return c.Status(400).JSON(fiber.Map{"error": "Username must be 3-30 characters long and contain only letters, numbers, underscores, or hyphens"})
	}

	if _, err := mail.ParseAddress(email); err != nil || len(email) > 100 {
		return c.Status(400).JSON(fiber.Map{"error": "Please provide a valid email address"})
	}

	if len(password) < 6 {
		return c.Status(400).JSON(fiber.Map{"error": "Password must be at least 6 characters long"})
	}
	if len(password) > 72 {
		return c.Status(400).JSON(fiber.Map{"error": "Password cannot exceed 72 characters"})
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to encrypt password"})
	}

	user := models.User{
		Username: username,
		Email:    email,
		Password: string(hashedPassword),
		IsPublic: true,
	}

	if err := database.DB.Create(&user).Error; err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Username or email is already registered"})
	}

	return c.Status(201).JSON(fiber.Map{
		"message": "User registered successfully",
		"user_id": user.ID,
		"user":    safeUserResponse(user),
	})
}

// Login authenticates user and returns JWT token
func Login(c *fiber.Ctx) error {
	var input AuthInput
	var user models.User

	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request payload"})
	}

	email := strings.ToLower(strings.TrimSpace(input.Email))
	password := input.Password

	if email == "" || password == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Email and password are required"})
	}

	database.DB.Where("LOWER(email) = ?", email).First(&user)
	if user.ID == 0 {
		return c.Status(401).JSON(fiber.Map{"error": "Invalid email or password"})
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "Invalid email or password"})
	}

	token := jwt.New(jwt.SigningMethodHS256)
	claims := token.Claims.(jwt.MapClaims)
	claims["user_id"] = user.ID
	claims["exp"] = time.Now().Add(time.Hour * 72).Unix() // 3 days expiration

	t, err := token.SignedString(config.JWTSecret())
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to generate authentication token"})
	}

	return c.JSON(fiber.Map{
		"message": "Login successful",
		"token":   t,
		"user_id": user.ID,
		"user":    safeUserResponse(user),
	})
}

// GetContextUserID mengambil user_id yang dipasang middleware Protected.
//
// Mengembalikan fiber.Error (bukan hasil c.JSON) supaya caller yang menulis
// `if err != nil { return err }` benar-benar berhenti. Versi lama mengembalikan
// nilai dari c.JSON yang biasanya nil, sehingga handler lanjut dengan userID 0.
func GetContextUserID(c *fiber.Ctx) (uint, error) {
	id, ok := c.Locals("user_id").(float64)
	if !ok || id <= 0 {
		return 0, fiber.NewError(fiber.StatusUnauthorized, "Unauthorized access")
	}
	return uint(id), nil
}

func GetMe(c *fiber.Ctx) error {
	userID, err := GetContextUserID(c)
	if err != nil {
		return err
	}

	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "User profile not found"})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    safeUserResponse(user),
	})
}

func PatchMe(c *fiber.Ctx) error {
	userID, err := GetContextUserID(c)
	if err != nil {
		return err
	}

	var input ProfileInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid JSON input"})
	}

	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "User profile not found"})
	}

	cleanBio := strings.TrimSpace(input.Bio)
	if len([]rune(cleanBio)) > 500 {
		return c.Status(400).JSON(fiber.Map{"error": "Bio cannot exceed 500 characters"})
	}
	user.Bio = html.EscapeString(cleanBio)

	cleanAvatarURL := strings.TrimSpace(input.AvatarURL)
	if cleanAvatarURL != "" {
		if !strings.HasPrefix(cleanAvatarURL, "http://") && !strings.HasPrefix(cleanAvatarURL, "https://") && !strings.HasPrefix(cleanAvatarURL, "/uploads/") && !strings.HasPrefix(cleanAvatarURL, "uploads/") && !strings.HasPrefix(cleanAvatarURL, "/api/uploads/") {
			return c.Status(400).JSON(fiber.Map{"error": "Invalid avatar URL format"})
		}
		if len(cleanAvatarURL) > 500 {
			return c.Status(400).JSON(fiber.Map{"error": "Avatar URL is too long"})
		}
		user.AvatarURL = cleanAvatarURL
	}

	if input.IsPublic != nil {
		user.IsPublic = *input.IsPublic
	}

	if err := database.DB.Save(&user).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to update profile"})
	}

	return c.JSON(fiber.Map{
		"message": "Profile updated successfully",
		"data":    safeUserResponse(user),
	})
}

// detectImageExt menentukan format gambar dari magic byte di awal file dan
// mengembalikan ekstensi yang sesuai. Nama file dan Content-Type dari client
// sengaja tidak dipakai karena keduanya bisa diisi apa saja oleh pengirim.
func detectImageExt(buf []byte) (string, bool) {
	switch {
	case len(buf) >= 3 && buf[0] == 0xFF && buf[1] == 0xD8 && buf[2] == 0xFF:
		return ".jpg", true
	case len(buf) >= 8 && string(buf[:8]) == "\x89PNG\r\n\x1a\n":
		return ".png", true
	case len(buf) >= 6 && (string(buf[:6]) == "GIF87a" || string(buf[:6]) == "GIF89a"):
		return ".gif", true
	case len(buf) >= 12 && string(buf[:4]) == "RIFF" && string(buf[8:12]) == "WEBP":
		return ".webp", true
	}
	return "", false
}

func getAvatarUploadDir() string {
	custom := strings.TrimSpace(os.Getenv("UPLOAD_DIR"))
	if custom != "" {
		p := filepath.Join(custom, "avatars")
		if err := os.MkdirAll(p, 0o755); err == nil {
			return p
		}
	}

	// 1. Try relative ./uploads/avatars
	p := "./uploads/avatars"
	if err := os.MkdirAll(p, 0o755); err == nil {
		return p
	}

	// 2. Try directory of running executable
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		p = filepath.Join(exeDir, "uploads", "avatars")
		if err := os.MkdirAll(p, 0o755); err == nil {
			return p
		}
	}

	// 3. Fallback to /tmp/uploads/avatars
	p = "/tmp/uploads/avatars"
	_ = os.MkdirAll(p, 0o755)
	return p
}

// UploadAvatar handles direct file upload for user avatar with robust validation
func UploadAvatar(c *fiber.Ctx) error {
	userID, err := GetContextUserID(c)
	if err != nil {
		return err
	}

	file, err := c.FormFile("avatar")
	if err != nil {
		file, err = c.FormFile("file")
	}
	if err != nil {
		file, err = c.FormFile("image")
	}
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Avatar image file is required"})
	}

	// 10MB max size
	if file.Size > 10*1024*1024 {
		return c.Status(400).JSON(fiber.Map{"error": "Image size exceeds maximum limit of 10MB"})
	}

	src, err := file.Open()
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Failed to open uploaded file for verification"})
	}
	buf := make([]byte, 16)
	n, err := io.ReadFull(src, buf)
	src.Close()
	if err != nil && err != io.ErrUnexpectedEOF {
		return c.Status(400).JSON(fiber.Map{"error": "Failed to inspect file format header"})
	}

	ext, ok := detectImageExt(buf[:n])
	if !ok {
		return c.Status(400).JSON(fiber.Map{"error": "Allowed image formats: JPG, PNG, WEBP, GIF"})
	}

	uploadDir := getAvatarUploadDir()
	filename := fmt.Sprintf("avatar_%d_%d%s", userID, time.Now().UnixNano(), ext)
	savePath := filepath.Join(uploadDir, filename)

	if err := c.SaveFile(file, savePath); err != nil {
		log.Printf("upload avatar user %d: %v", userID, err)
		return c.Status(500).JSON(fiber.Map{"error": "Failed to save avatar image file"})
	}

	avatarURL := "/uploads/avatars/" + filename

	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "User not found"})
	}

	user.AvatarURL = avatarURL
	if err := database.DB.Save(&user).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to update user avatar in database"})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Avatar uploaded successfully",
		"data":    safeUserResponse(user),
	})
}
