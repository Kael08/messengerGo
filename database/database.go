package database

import (
	"database/sql"
	"log"
	"messengerGo/models"
	"os"
	"path/filepath"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"github.com/pressly/goose/v3"
)

var DB *gorm.DB

// InitDB инициализирует подключение к базе данных
func InitDB(databaseURL string) error {
	var err error
	DB, err = gorm.Open(postgres.Open(databaseURL), &gorm.Config{})
	if err != nil {
		return err
	}

	// Получаем *sql.DB для goose
	sqlDB, err := DB.DB()
	if err != nil || sqlDB == nil {
		return sql.ErrConnDone
	}

	// Выполнение миграций через goose
	migrationSuccess := func() bool {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("Warning: Goose migrations panicked: %v", r)
				log.Println("Falling back to AutoMigrate...")
			}
		}()

		log.Println("Running database migrations via goose...")
		
		if err := goose.SetDialect("postgres"); err != nil {
			log.Printf("Warning: Failed to set dialect: %v", err)
			return false
		}

		// Определяем директорию миграций (из переменной окружения или по умолчанию)
		migrationsDir := os.Getenv("MIGRATIONS_DIR")
		if migrationsDir == "" {
			migrationsDir = "migrations"
		}

		// Используем файловую систему для миграций
		migrationsPath := filepath.Clean(migrationsDir)
		if _, err := os.Stat(migrationsPath); err == nil {
			if err := goose.Up(sqlDB, migrationsPath); err != nil {
				log.Printf("Warning: Goose migrations failed: %v", err)
				return false
			}
			log.Println("Goose migrations completed successfully")
			return true
		}
		log.Printf("Migrations directory '%s' not found", migrationsPath)
		return false
	}()

	// Если goose не сработал, используем AutoMigrate
	if !migrationSuccess {
		log.Println("Using AutoMigrate for database migrations...")
		if err := DB.AutoMigrate(&models.Chat{}, &models.Message{}); err != nil {
			return err
		}
		log.Println("AutoMigrate completed successfully")
	}

	return nil
}

// GetSQLDB возвращает *sql.DB для прямых SQL запросов
func GetSQLDB() (*sql.DB, error) {
	if DB == nil {
		return nil, sql.ErrConnDone
	}
	return DB.DB()
}

// CloseDB закрывает подключение к базе данных
func CloseDB() error {
	if DB != nil {
		sqlDB, err := DB.DB()
		if err != nil {
			return err
		}
		return sqlDB.Close()
	}
	return nil
}

