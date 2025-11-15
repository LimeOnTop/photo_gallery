package repository

import (
	"database/sql"
	"os"
	"photo_gallery/entity"
	"testing"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// setupTestDB создает тестовую БД
func setupTestDB(t *testing.T) *sql.DB {
	dbPath := "test_photos.db"
	// Удаляем тестовую БД, если она существует
	os.Remove(dbPath)

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		t.Fatalf("Failed to open test database: %v", err)
	}

	if err := InitSchema(db); err != nil {
		t.Fatalf("Failed to initialize schema: %v", err)
	}

	return db
}

// teardownTestDB удаляет тестовую БД
func teardownTestDB(t *testing.T, db *sql.DB) {
	db.Close()
	os.Remove("test_photos.db")
}

func TestPhotoRepository_Create(t *testing.T) {
	db := setupTestDB(t)
	defer teardownTestDB(t, db)

	repo := NewPhotoRepository(db)

	photo := &entity.Photo{
		Filename:     "test.jpg",
		OriginalPath: "uploads/test.jpg",
		PreviewPath:  "previews/preview_test.jpg",
		Size:         1024,
		Width:        1920,
		Height:       1080,
		CreatedAt:    time.Now(),
	}

	err := repo.Create(photo)
	if err != nil {
		t.Fatalf("Failed to create photo: %v", err)
	}

	if photo.ID == 0 {
		t.Error("Photo ID should be set after creation")
	}
}

func TestPhotoRepository_GetByID(t *testing.T) {
	db := setupTestDB(t)
	defer teardownTestDB(t, db)

	repo := NewPhotoRepository(db)

	// Создаем фотографию
	photo := &entity.Photo{
		Filename:     "test.jpg",
		OriginalPath: "uploads/test.jpg",
		PreviewPath:  "previews/preview_test.jpg",
		Size:         1024,
		Width:        1920,
		Height:       1080,
		CreatedAt:    time.Now(),
	}

	err := repo.Create(photo)
	if err != nil {
		t.Fatalf("Failed to create photo: %v", err)
	}

	// Получаем фотографию по ID
	retrieved, err := repo.GetByID(photo.ID)
	if err != nil {
		t.Fatalf("Failed to get photo: %v", err)
	}

	if retrieved == nil {
		t.Fatal("Photo should not be nil")
	}

	if retrieved.ID != photo.ID {
		t.Errorf("Expected ID %d, got %d", photo.ID, retrieved.ID)
	}
	if retrieved.Filename != photo.Filename {
		t.Errorf("Expected filename %s, got %s", photo.Filename, retrieved.Filename)
	}

	// Проверяем несуществующий ID
	notFound, err := repo.GetByID(999)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if notFound != nil {
		t.Error("Photo with non-existent ID should return nil")
	}
}

func TestPhotoRepository_GetAll(t *testing.T) {
	db := setupTestDB(t)
	defer teardownTestDB(t, db)

	repo := NewPhotoRepository(db)

	// Создаем несколько фотографий
	photos := []*entity.Photo{
		{
			Filename:     "test1.jpg",
			OriginalPath: "uploads/test1.jpg",
			PreviewPath:  "previews/preview_test1.jpg",
			Size:         1024,
			Width:        1920,
			Height:       1080,
			CreatedAt:    time.Now(),
		},
		{
			Filename:     "test2.jpg",
			OriginalPath: "uploads/test2.jpg",
			PreviewPath:  "previews/preview_test2.jpg",
			Size:         2048,
			Width:        1280,
			Height:       720,
			CreatedAt:    time.Now(),
		},
	}

	for _, photo := range photos {
		if err := repo.Create(photo); err != nil {
			t.Fatalf("Failed to create photo: %v", err)
		}
	}

	// Получаем все фотографии
	allPhotos, err := repo.GetAll()
	if err != nil {
		t.Fatalf("Failed to get all photos: %v", err)
	}

	if len(allPhotos) != 2 {
		t.Errorf("Expected 2 photos, got %d", len(allPhotos))
	}
}

func TestPhotoRepository_Delete(t *testing.T) {
	db := setupTestDB(t)
	defer teardownTestDB(t, db)

	repo := NewPhotoRepository(db)

	// Создаем фотографию
	photo := &entity.Photo{
		Filename:     "test.jpg",
		OriginalPath: "uploads/test.jpg",
		PreviewPath:  "previews/preview_test.jpg",
		Size:         1024,
		Width:        1920,
		Height:       1080,
		CreatedAt:    time.Now(),
	}

	err := repo.Create(photo)
	if err != nil {
		t.Fatalf("Failed to create photo: %v", err)
	}

	// Удаляем фотографию
	err = repo.Delete(photo.ID)
	if err != nil {
		t.Fatalf("Failed to delete photo: %v", err)
	}

	// Проверяем, что фотография удалена
	deleted, err := repo.GetByID(photo.ID)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if deleted != nil {
		t.Error("Photo should be deleted")
	}
}
