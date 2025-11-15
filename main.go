package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"photo_gallery/app"
	"photo_gallery/repository"
	"photo_gallery/service"
	"photo_gallery/usecase"

	_ "github.com/mattn/go-sqlite3"
)

const (
	defaultPort       = "8080"
	defaultDBPath     = "photos.db"
	defaultUploadDir  = "uploads"
	defaultPreviewDir = "previews"
	maxPreviewWidth   = 300
	maxPreviewHeight  = 300
)

func main() {
	// Получаем параметры из переменных окружения или используем значения по умолчанию
	port := getEnv("PORT", defaultPort)
	dbPath := getEnv("DB_PATH", defaultDBPath)
	uploadDir := getEnv("UPLOAD_DIR", defaultUploadDir)
	previewDir := getEnv("PREVIEW_DIR", defaultPreviewDir)

	// Инициализируем БД
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	// Проверяем соединение с БД
	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	// Инициализируем схему БД
	if err := repository.InitSchema(db); err != nil {
		log.Fatalf("Failed to initialize database schema: %v", err)
	}

	// Создаем слои приложения
	photoRepo := repository.NewPhotoRepository(db)
	imageService := service.NewImageService()
	photoUsecase := usecase.NewPhotoUsecase(
		photoRepo,
		imageService,
		uploadDir,
		previewDir,
		maxPreviewWidth,
		maxPreviewHeight,
	)

	// Создаем HTTP обработчики
	handler := app.NewHandler(photoUsecase)
	router := app.NewRouter(handler)

	// Запускаем сервер
	addr := ":" + port
	log.Printf("Server starting on %s", addr)
	log.Printf("Upload directory: %s", uploadDir)
	log.Printf("Preview directory: %s", previewDir)
	log.Printf("Database: %s", dbPath)

	if err := http.ListenAndServe(addr, router.SetupRoutes()); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

// getEnv получает значение переменной окружения или возвращает значение по умолчанию
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
