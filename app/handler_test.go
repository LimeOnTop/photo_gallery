package app

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"photo_gallery/entity"
	"testing"
	"time"
)

// mockPhotoUsecase мок для PhotoUsecase
type mockPhotoUsecase struct {
	photos      []*entity.Photo
	uploadError error
	deleteError error
}

func (m *mockPhotoUsecase) UploadPhoto(filename string, file io.Reader) (*entity.Photo, error) {
	if m.uploadError != nil {
		return nil, m.uploadError
	}

	photo := &entity.Photo{
		ID:           int64(len(m.photos) + 1),
		Filename:     filename,
		OriginalPath: "uploads/test.jpg",
		PreviewPath:  "previews/preview_test.jpg",
		Size:         1024,
		Width:        1920,
		Height:       1080,
		CreatedAt:    time.Now(),
	}
	m.photos = append(m.photos, photo)
	return photo, nil
}

func (m *mockPhotoUsecase) ListPhotos() ([]*entity.Photo, error) {
	return m.photos, nil
}

func (m *mockPhotoUsecase) DeletePhoto(id int64) error {
	if m.deleteError != nil {
		return m.deleteError
	}

	for i, photo := range m.photos {
		if photo.ID == id {
			m.photos = append(m.photos[:i], m.photos[i+1:]...)
			return nil
		}
	}
	return &notFoundError{message: "photo not found"}
}

type notFoundError struct {
	message string
}

func (e *notFoundError) Error() string {
	return e.message
}

// createTestImage создает тестовое изображение в байтах
func createTestImage() []byte {
	img := image.NewRGBA(image.Rect(0, 0, 100, 100))
	for y := 0; y < 100; y++ {
		for x := 0; x < 100; x++ {
			img.Set(x, y, color.RGBA{R: 128, G: 128, B: 128, A: 255})
		}
	}

	var buf bytes.Buffer
	jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90})
	return buf.Bytes()
}

func TestHandler_UploadPhoto(t *testing.T) {
	mockUsecase := &mockPhotoUsecase{}
	handler := NewHandler(mockUsecase)

	// Создаем multipart form с изображением
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	part, err := writer.CreateFormFile("photo", "test.jpg")
	if err != nil {
		t.Fatalf("Failed to create form file: %v", err)
	}

	imageData := createTestImage()
	part.Write(imageData)
	writer.Close()

	req := httptest.NewRequest(http.MethodPost, "/photos", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	w := httptest.NewRecorder()

	handler.UploadPhoto(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status %d, got %d", http.StatusCreated, w.Code)
	}

	var photo entity.Photo
	if err := json.NewDecoder(w.Body).Decode(&photo); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if photo.Filename != "test.jpg" {
		t.Errorf("Expected filename 'test.jpg', got '%s'", photo.Filename)
	}
}

func TestHandler_UploadPhoto_InvalidFile(t *testing.T) {
	mockUsecase := &mockPhotoUsecase{}
	handler := NewHandler(mockUsecase)

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	part, _ := writer.CreateFormFile("photo", "test.txt")
	part.Write([]byte("not an image"))
	writer.Close()

	req := httptest.NewRequest(http.MethodPost, "/photos", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	w := httptest.NewRecorder()

	handler.UploadPhoto(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestHandler_ListPhotos(t *testing.T) {
	mockUsecase := &mockPhotoUsecase{
		photos: []*entity.Photo{
			{
				ID:           1,
				Filename:     "test1.jpg",
				OriginalPath: "uploads/test1.jpg",
				PreviewPath:  "previews/preview_test1.jpg",
				Size:         1024,
				Width:        1920,
				Height:       1080,
				CreatedAt:    time.Now(),
			},
			{
				ID:           2,
				Filename:     "test2.jpg",
				OriginalPath: "uploads/test2.jpg",
				PreviewPath:  "previews/preview_test2.jpg",
				Size:         2048,
				Width:        1280,
				Height:       720,
				CreatedAt:    time.Now(),
			},
		},
	}
	handler := NewHandler(mockUsecase)

	req := httptest.NewRequest(http.MethodGet, "/photos", nil)
	w := httptest.NewRecorder()

	handler.ListPhotos(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	var photos []*entity.Photo
	if err := json.NewDecoder(w.Body).Decode(&photos); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if len(photos) != 2 {
		t.Errorf("Expected 2 photos, got %d", len(photos))
	}
}

func TestHandler_DeletePhoto(t *testing.T) {
	mockUsecase := &mockPhotoUsecase{
		photos: []*entity.Photo{
			{
				ID:           1,
				Filename:     "test.jpg",
				OriginalPath: "uploads/test.jpg",
				PreviewPath:  "previews/preview_test.jpg",
				Size:         1024,
				Width:        1920,
				Height:       1080,
				CreatedAt:    time.Now(),
			},
		},
	}
	handler := NewHandler(mockUsecase)

	req := httptest.NewRequest(http.MethodDelete, "/photos/1", nil)
	w := httptest.NewRecorder()

	handler.DeletePhoto(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	var response map[string]string
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if response["message"] != "Photo deleted successfully" {
		t.Errorf("Expected success message, got '%s'", response["message"])
	}
}

func TestHandler_DeletePhoto_NotFound(t *testing.T) {
	mockUsecase := &mockPhotoUsecase{
		photos: []*entity.Photo{},
	}
	handler := NewHandler(mockUsecase)

	req := httptest.NewRequest(http.MethodDelete, "/photos/999", nil)
	w := httptest.NewRecorder()

	handler.DeletePhoto(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status %d, got %d", http.StatusNotFound, w.Code)
	}
}

func TestHandler_DeletePhoto_InvalidID(t *testing.T) {
	mockUsecase := &mockPhotoUsecase{}
	handler := NewHandler(mockUsecase)

	req := httptest.NewRequest(http.MethodDelete, "/photos/invalid", nil)
	w := httptest.NewRecorder()

	handler.DeletePhoto(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d, got %d", http.StatusBadRequest, w.Code)
	}
}

func TestIsImageFile(t *testing.T) {
	tests := []struct {
		filename string
		expected bool
	}{
		{"photo.jpg", true},
		{"photo.JPG", true},
		{"photo.jpeg", true},
		{"photo.png", true},
		{"photo.txt", false},
		{"photo", false},
	}

	for _, tt := range tests {
		t.Run(tt.filename, func(t *testing.T) {
			result := isImageFile(tt.filename)
			if result != tt.expected {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}
