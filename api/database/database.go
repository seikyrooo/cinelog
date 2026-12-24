package database

import (
	"log"
	"os"
	"strings"
	"time"

	"cinelog-api/models"

	"github.com/glebarez/sqlite"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func ConnectDB() {
	dsn := strings.TrimSpace(os.Getenv("DB_DSN"))

	var dialector gorm.Dialector
	if dsn == "" || strings.HasSuffix(dsn, ".db") || strings.HasPrefix(dsn, "sqlite:") {
		dbFile := dsn
		if dbFile == "" || strings.HasPrefix(dbFile, "sqlite:") {
			dbFile = "cinelog.db"
		}
		dialector = sqlite.Open(dbFile)
		log.Printf("Connecting to SQLite database: %s", dbFile)
	} else {
		dialector = postgres.Open(dsn)
		log.Println("Connecting to PostgreSQL database...")
	}

	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logLevelFromEnv()),
	})

	if err != nil {
		log.Fatal("Could not connect to the database: ", err)
	}

	log.Println("Connected to the database.")

	// Configure connection pooling for high throughput and connection reuse
	if sqlDB, err := db.DB(); err == nil {
		sqlDB.SetMaxIdleConns(20)
		sqlDB.SetMaxOpenConns(100)
		sqlDB.SetConnMaxLifetime(1 * time.Hour)
		sqlDB.SetConnMaxIdleTime(15 * time.Minute)
	}

	// Media and UserMediaEntry are stored in the movies and user_lists tables.
	err = db.AutoMigrate(
		&models.User{},
		&models.Media{},
		&models.MediaSeason{},
		&models.MediaEpisode{},
		&models.UserMediaEntry{},
		&models.UserTVProgress{},
		&models.EpisodeWatch{},
		&models.Rewatch{},
		&models.Dismissal{},
		&models.Collection{},
		&models.CollectionItem{},
		&models.UserFollow{},
		&models.ActivityLike{},
		&models.ActivityComment{},
		&models.Notification{},
	)
	if err != nil {
		log.Fatal("Database migration failed: ", err)
	}

	// Backfill any NULL or unset is_public in users table to true
	_ = db.Exec("UPDATE users SET is_public = true WHERE is_public IS NULL").Error
	// The feed query treats a NULL is_public_feed as public, while Go reads NULL as
	// false. Filling the column keeps both checks in agreement.
	_ = db.Exec("UPDATE user_lists SET is_public_feed = true WHERE is_public_feed IS NULL").Error

	// Clean up existing usernames with spaces by replacing spaces with underscores
	_ = db.Exec("UPDATE users SET username = REPLACE(TRIM(username), ' ', '_') WHERE username LIKE '% %'").Error

	// Automatically convert all rated movie watchlist items (rating > 0) to 'completed' (watched)
	_ = db.Exec(`
		UPDATE user_lists 
		SET status = 'completed' 
		WHERE rating > 0 
		  AND status <> 'completed'
		  AND movie_id IN (SELECT id FROM movies WHERE media_type = 'movie')
	`).Error

	log.Println("Database migration finished.")
	DB = db
}

// logLevelFromEnv reads DB_LOG_LEVEL (silent, error, warn, info). The default is
// warn; info prints every SQL query.
func logLevelFromEnv() logger.LogLevel {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("DB_LOG_LEVEL"))) {
	case "silent":
		return logger.Silent
	case "error":
		return logger.Error
	case "info":
		return logger.Info
	default:
		return logger.Warn
	}
}
