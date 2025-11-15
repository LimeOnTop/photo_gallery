package service

import (
	"image"
	"image/jpeg"
	_ "image/png" // Регистрирует PNG декодер для image.Decode
	"os"
	"path/filepath"
	"strings"
)

// ImageService предоставляет функции для обработки изображений
type ImageService interface {
	GeneratePreview(originalPath, previewPath string, maxWidth, maxHeight int) (width, height int, err error)
}

// imageService реализация сервиса обработки изображений
type imageService struct{}

// NewImageService создает новый экземпляр сервиса обработки изображений
func NewImageService() ImageService {
	return &imageService{}
}

// GeneratePreview создает превью изображения с заданными максимальными размерами
func (s *imageService) GeneratePreview(originalPath, previewPath string, maxWidth, maxHeight int) (width, height int, err error) {
	// Открываем оригинальное изображение
	file, err := os.Open(originalPath)
	if err != nil {
		return 0, 0, err
	}
	defer file.Close()

	// Декодируем изображение
	img, format, err := image.Decode(file)
	if err != nil {
		return 0, 0, err
	}

	// Получаем размеры оригинального изображения
	bounds := img.Bounds()
	origWidth := bounds.Dx()
	origHeight := bounds.Dy()

	// Вычисляем новые размеры с сохранением пропорций
	newWidth, newHeight := calculateDimensions(origWidth, origHeight, maxWidth, maxHeight)

	// Создаем новое изображение для превью
	previewImg := resizeImage(img, newWidth, newHeight)

	// Создаем директорию для превью, если её нет
	previewDir := filepath.Dir(previewPath)
	if err := os.MkdirAll(previewDir, 0755); err != nil {
		return 0, 0, err
	}

	// Сохраняем превью
	previewFile, err := os.Create(previewPath)
	if err != nil {
		return 0, 0, err
	}
	defer previewFile.Close()

	// Сохраняем в формате JPEG для превью
	if err := jpeg.Encode(previewFile, previewImg, &jpeg.Options{Quality: 85}); err != nil {
		return 0, 0, err
	}

	// Игнорируем формат оригинала, всегда сохраняем как JPEG для превью
	_ = format

	return newWidth, newHeight, nil
}

// calculateDimensions вычисляет новые размеры с сохранением пропорций
func calculateDimensions(origWidth, origHeight, maxWidth, maxHeight int) (int, int) {
	widthRatio := float64(maxWidth) / float64(origWidth)
	heightRatio := float64(maxHeight) / float64(origHeight)

	ratio := widthRatio
	if heightRatio < widthRatio {
		ratio = heightRatio
	}

	newWidth := int(float64(origWidth) * ratio)
	newHeight := int(float64(origHeight) * ratio)

	return newWidth, newHeight
}

// resizeImage изменяет размер изображения используя простой алгоритм ближайшего соседа
func resizeImage(img image.Image, width, height int) image.Image {
	bounds := img.Bounds()
	origWidth := bounds.Dx()
	origHeight := bounds.Dy()

	// Создаем новое изображение
	resized := image.NewRGBA(image.Rect(0, 0, width, height))

	// Масштабируем используя алгоритм ближайшего соседа
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			// Вычисляем координаты в оригинальном изображении
			srcX := x * origWidth / width
			srcY := y * origHeight / height

			// Копируем пиксель
			resized.Set(x, y, img.At(bounds.Min.X+srcX, bounds.Min.Y+srcY))
		}
	}

	return resized
}

// GetImageFormat определяет формат изображения по расширению файла
func GetImageFormat(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".jpg", ".jpeg":
		return "jpeg"
	case ".png":
		return "png"
	default:
		return ""
	}
}
