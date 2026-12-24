package controllers

import (
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"cinelog-api/config"
	"cinelog-api/database"
	"cinelog-api/models"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// TokenTTL is how long a token lasts. The web app trades a token for a fresh
// one through /auth/refresh, so an account in use stays signed in.
const TokenTTL = 72 * time.Hour

const minPasswordLen = 8

// checkPassword returns the reason a new password is refused, or "".
// bcrypt ignores everything past 72 bytes, hence the upper limit.
func checkPassword(p string) string {
	if len(p) < minPasswordLen {
		return "Password must be at least 8 characters long"
	}
	if len(p) > 72 {
		return "Password cannot exceed 72 characters"
	}
	return ""
}

func issueToken(user models.User) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"ver":     user.TokenVersion,
		"exp":     time.Now().Add(TokenTTL).Unix(),
	})
	return token.SignedString(config.JWTSecret())
}

// RefreshToken returns a new token for a session that is still valid.
func RefreshToken(c *fiber.Ctx) error {
	userID, err := GetContextUserID(c)
	if err != nil {
		return err
	}
	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "Unauthorized"})
	}
	t, err := issueToken(user)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to generate authentication token"})
	}
	return c.JSON(fiber.Map{"token": t})
}

type passwordChangeInput struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

// ChangePassword replaces the password and signs out every other session.
// The response carries a new token for the device that made the change.
func ChangePassword(c *fiber.Ctx) error {
	userID, err := GetContextUserID(c)
	if err != nil {
		return err
	}
	var input passwordChangeInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request payload"})
	}
	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "User not found"})
	}
	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.CurrentPassword)) != nil {
		return c.Status(403).JSON(fiber.Map{"error": "Current password is wrong"})
	}
	if msg := checkPassword(input.NewPassword); msg != "" {
		return c.Status(400).JSON(fiber.Map{"error": msg})
	}
	if input.NewPassword == input.CurrentPassword {
		return c.Status(400).JSON(fiber.Map{"error": "The new password is the same as the current one"})
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(input.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to encrypt password"})
	}
	user.Password = string(hash)
	user.TokenVersion++
	if err := database.DB.Model(&user).Select("password", "token_version").Updates(&user).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to save the new password"})
	}

	t, err := issueToken(user)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "Failed to generate authentication token"})
	}
	return c.JSON(fiber.Map{"message": "Password changed", "token": t})
}

type deleteAccountInput struct {
	Password string `json:"password"`
}

// DeleteAccount removes the user and everything that points at them: library
// entries with their progress, follows both ways, likes and comments they made
// or that sit on their entries, and notifications they sent or received.
func DeleteAccount(c *fiber.Ctx) error {
	userID, err := GetContextUserID(c)
	if err != nil {
		return err
	}
	var input deleteAccountInput
	if err := c.BodyParser(&input); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid request payload"})
	}
	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "User not found"})
	}
	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)) != nil {
		return c.Status(403).JSON(fiber.Map{"error": "Password is wrong"})
	}

	err = database.DB.Transaction(func(tx *gorm.DB) error {
		entries := tx.Model(&models.UserMediaEntry{}).Select("id").Where("user_id = ?", userID)
		steps := []*gorm.DB{
			tx.Where("user_media_entry_id IN (?)", entries).Delete(&models.UserTVProgress{}),
			tx.Where("user_media_entry_id IN (?)", entries).Delete(&models.EpisodeWatch{}),
			tx.Where("user_media_entry_id IN (?)", entries).Delete(&models.Rewatch{}),
			tx.Where("user_id = ?", userID).Delete(&models.Dismissal{}),
			tx.Where("user_id = ? OR user_media_entry_id IN (?)", userID, entries).Delete(&models.ActivityLike{}),
			tx.Where("user_id = ? OR user_media_entry_id IN (?)", userID, entries).Delete(&models.ActivityComment{}),
			tx.Where("recipient_user_id = ? OR actor_user_id = ?", userID, userID).Delete(&models.Notification{}),
			tx.Where("follower_user_id = ? OR following_user_id = ?", userID, userID).Delete(&models.UserFollow{}),
			tx.Where("collection_id IN (?)", tx.Model(&models.Collection{}).Select("id").Where("user_id = ?", userID)).Delete(&models.CollectionItem{}),
			tx.Where("user_id = ?", userID).Delete(&models.Collection{}),
			tx.Where("user_id = ?", userID).Delete(&models.UserMediaEntry{}),
			tx.Delete(&models.User{}, userID),
		}
		for _, step := range steps {
			if step.Error != nil {
				return step.Error
			}
		}
		return nil
	})
	if err != nil {
		log.Printf("delete account %d: %v", userID, err)
		return c.Status(500).JSON(fiber.Map{"error": "Failed to delete the account"})
	}

	removeAvatarFile(user.AvatarURL)
	return c.JSON(fiber.Map{"message": "Account deleted"})
}

func removeAvatarFile(avatarURL string) {
	const prefix = "/uploads/avatars/"
	if !strings.HasPrefix(avatarURL, prefix) {
		return
	}
	name := filepath.Base(avatarURL)
	if err := os.Remove(filepath.Join(getAvatarUploadDir(), name)); err != nil && !os.IsNotExist(err) {
		log.Printf("remove avatar %s: %v", name, err)
	}
}
