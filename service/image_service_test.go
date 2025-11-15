package service

import (
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"
)

// createTestImage создает тестовое изображение
func createTestImage(t *testing.T, path string, width, height int) {
	img := image.NewRGBA(image.Rect(0, 0, width, height))

	// Заполняем изображение градиентом
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			r := uint8(x * 255 / width)
			g := uint8(y * 255 / height)
			img.Set(x, y, color.RGBA{R: r, G: g, B: 128, A: 255})
		}
	}

	// Создаем директорию, если её нет
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatalf("Failed to create directory: %v", err)
	}

	// Сохраняем изображение
	file, err := os.Create(path)
	if err != nil {
		t.Fatalf("Failed to create file: %v", err)
	}
	defer file.Close()

	if err := jpeg.Encode(file, img, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatalf("Failed to encode image: %v", err)
	}
}

func TestImageService_GeneratePreview(t *testing.T) {
	service := NewImageService()

	// Создаем тестовое изображение
	testDir := "test_images"
	originalPath := filepath.Join(testDir, "original.jpg")
	previewPath := filepath.Join(testDir, "preview.jpg")

	createTestImage(t, originalPath, 1920, 1080)
	defer os.RemoveAll(testDir)

	// Генерируем превью
	width, height, err := service.GeneratePreview(originalPath, previewPath, 300, 300)
	if err != nil {
		t.Fatalf("Failed to generate preview: %v", err)
	}

	// Проверяем размеры превью
	if width > 300 || height > 300 {
		t.Errorf("Preview dimensions (%d x %d) exceed maximum (300 x 300)", width, height)
	}

	// Проверяем, что файл превью создан
	if _, err := os.Stat(previewPath); os.IsNotExist(err) {
		t.Error("Preview file was not created")
	}

	// Проверяем пропорции (должны сохраняться)
	expectedRatio := float64(1920) / float64(1080)
	actualRatio := float64(width) / float64(height)

	if actualRatio < expectedRatio*0.99 || actualRatio > expectedRatio*1.01 {
		t.Errorf("Aspect ratio not preserved. Expected ~%.2f, got %.2f", expectedRatio, actualRatio)
	}
}

func TestImageService_GeneratePreview_SmallImage(t *testing.T) {
	service := NewImageService()

	testDir := "test_images"
	originalPath := filepath.Join(testDir, "small.jpg")
	previewPath := filepath.Join(testDir, "small_preview.jpg")

	// Создаем маленькое изображение (меньше максимального размера превью)
	createTestImage(t, originalPath, 100, 100)
	defer os.RemoveAll(testDir)

	width, height, err := service.GeneratePreview(originalPath, previewPath, 300, 300)
	if err != nil {
		t.Fatalf("Failed to generate preview: %v", err)
	}

	// Для маленьких изображений размеры могут остаться такими же или быть увеличены
	// Главное, чтобы не превышали максимум
	if width > 300 || height > 300 {
		t.Errorf("Preview dimensions (%d x %d) exceed maximum (300 x 300)", width, height)
	}
}

func TestGetImageFormat(t *testing.T) {
	tests := []struct {
		filename string
		expected string
	}{
		{"photo.jpg", "jpeg"},
		{"photo.JPG", "jpeg"},
		{"photo.jpeg", "jpeg"},
		{"photo.JPEG", "jpeg"},
		{"photo.png", "png"},
		{"photo.PNG", "png"},
		{"photo.gif", ""},
		{"photo", ""},
	}

	for _, tt := range tests {
		t.Run(tt.filename, func(t *testing.T) {
			result := GetImageFormat(tt.filename)
			if result != tt.expected {
				t.Errorf("Expected %s, got %s", tt.expected, result)
			}
		})
	}
}
