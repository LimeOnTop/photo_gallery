package usecase

import (
	"bytes"
	"database/sql"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"photo_gallery/repository"
	"photo_gallery/service"
	"strings"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

// createMockImage создает тестовое изображение в памяти
func createMockImage(width, height int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, width, height))

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{R: 128, G: 128, B: 128, A: 255})
		}
	}

	var buf bytes.Buffer
	jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90})
	return buf.Bytes()
}

// setupTestUsecase создает usecase с тестовой БД
func setupTestUsecase(t *testing.T) (PhotoUsecase, *sql.DB, func()) {
	dbPath := "test_usecase.db"
	os.Remove(dbPath)

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		t.Fatalf("Failed to open database: %v", err)
	}

	if err := repository.InitSchema(db); err != nil {
		t.Fatalf("Failed to initialize schema: %v", err)
	}

	uploadDir := "test_uploads"
	previewDir := "test_previews"

	repo := repository.NewPhotoRepository(db)
	imageService := service.NewImageService()
	usecase := NewPhotoUsecase(repo, imageService, uploadDir, previewDir, 300, 300)

	cleanup := func() {
		db.Close()
		os.Remove(dbPath)
		os.RemoveAll(uploadDir)
		os.RemoveAll(previewDir)
	}

	return usecase, db, cleanup
}

func TestPhotoUsecase_UploadPhoto(t *testing.T) {
	usecase, _, cleanup := setupTestUsecase(t)
	defer cleanup()

	// Создаем тестовое изображение
	imageData := createMockImage(1920, 1080)
	reader := bytes.NewReader(imageData)

	photo, err := usecase.UploadPhoto("test.jpg", reader)
	if err != nil {
		t.Fatalf("Failed to upload photo: %v", err)
	}

	if photo.ID == 0 {
		t.Error("Photo ID should be set")
	}
	if photo.Filename != "test.jpg" {
		t.Errorf("Expected filename 'test.jpg', got '%s'", photo.Filename)
	}
	if photo.Width != 1920 || photo.Height != 1080 {
		t.Errorf("Expected dimensions 1920x1080, got %dx%d", photo.Width, photo.Height)
	}

	// Проверяем, что файлы созданы
	if _, err := os.Stat(photo.OriginalPath); os.IsNotExist(err) {
		t.Error("Original file was not created")
	}
	if _, err := os.Stat(photo.PreviewPath); os.IsNotExist(err) {
		t.Error("Preview file was not created")
	}
}

func TestPhotoUsecase_ListPhotos(t *testing.T) {
	usecase, _, cleanup := setupTestUsecase(t)
	defer cleanup()

	// Загружаем несколько фотографий
	for i := 0; i < 3; i++ {
		imageData := createMockImage(100, 100)
		reader := bytes.NewReader(imageData)
		_, err := usecase.UploadPhoto("test.jpg", reader)
		if err != nil {
			t.Fatalf("Failed to upload photo: %v", err)
		}
	}

	photos, err := usecase.ListPhotos()
	if err != nil {
		t.Fatalf("Failed to list photos: %v", err)
	}

	if len(photos) != 3 {
		t.Errorf("Expected 3 photos, got %d", len(photos))
	}
}

func TestPhotoUsecase_DeletePhoto(t *testing.T) {
	usecase, _, cleanup := setupTestUsecase(t)
	defer cleanup()

	// Загружаем фотографию
	imageData := createMockImage(100, 100)
	reader := bytes.NewReader(imageData)
	photo, err := usecase.UploadPhoto("test.jpg", reader)
	if err != nil {
		t.Fatalf("Failed to upload photo: %v", err)
	}

	originalPath := photo.OriginalPath
	previewPath := photo.PreviewPath

	// Удаляем фотографию
	err = usecase.DeletePhoto(photo.ID)
	if err != nil {
		t.Fatalf("Failed to delete photo: %v", err)
	}

	// Проверяем, что файлы удалены
	if _, err := os.Stat(originalPath); !os.IsNotExist(err) {
		t.Error("Original file should be deleted")
	}
	if _, err := os.Stat(previewPath); !os.IsNotExist(err) {
		t.Error("Preview file should be deleted")
	}

	// Проверяем, что фотография удалена из БД
	photos, err := usecase.ListPhotos()
	if err != nil {
		t.Fatalf("Failed to list photos: %v", err)
	}
	if len(photos) != 0 {
		t.Errorf("Expected 0 photos, got %d", len(photos))
	}
}

func TestPhotoUsecase_DeletePhoto_NotFound(t *testing.T) {
	usecase, _, cleanup := setupTestUsecase(t)
	defer cleanup()

	err := usecase.DeletePhoto(999)
	if err == nil {
		t.Error("Expected error when deleting non-existent photo")
	}
	if err != nil && !contains(err.Error(), "not found") {
		t.Errorf("Expected 'not found' error, got: %v", err)
	}
}

// contains проверяет, содержит ли строка подстроку
func contains(s, substr string) bool {
	return strings.Contains(s, substr)
}
