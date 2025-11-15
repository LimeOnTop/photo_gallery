package usecase

import (
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"photo_gallery/entity"
	"photo_gallery/repository"
	"photo_gallery/service"
	"time"
)

// PhotoUsecase определяет бизнес-логику работы с фотографиями
type PhotoUsecase interface {
	UploadPhoto(filename string, file io.Reader) (*entity.Photo, error)
	ListPhotos() ([]*entity.Photo, error)
	DeletePhoto(id int64) error
}

// photoUsecase реализация use case для фотографий
type photoUsecase struct {
	repo         repository.PhotoRepository
	imageService service.ImageService
	uploadDir    string
	previewDir   string
	maxPreviewW  int
	maxPreviewH  int
}

// NewPhotoUsecase создает новый экземпляр use case
func NewPhotoUsecase(
	repo repository.PhotoRepository,
	imageService service.ImageService,
	uploadDir, previewDir string,
	maxPreviewW, maxPreviewH int,
) PhotoUsecase {
	return &photoUsecase{
		repo:         repo,
		imageService: imageService,
		uploadDir:    uploadDir,
		previewDir:   previewDir,
		maxPreviewW:  maxPreviewW,
		maxPreviewH:  maxPreviewH,
	}
}

// UploadPhoto загружает фотографию, создает превью и сохраняет данные в БД
func (u *photoUsecase) UploadPhoto(filename string, file io.Reader) (*entity.Photo, error) {
	// Создаем директорию для загрузок, если её нет
	if err := os.MkdirAll(u.uploadDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create upload directory: %w", err)
	}

	// Генерируем уникальное имя файла
	timestamp := time.Now().Unix()
	uniqueFilename := fmt.Sprintf("%d_%s", timestamp, filename)
	originalPath := filepath.Join(u.uploadDir, uniqueFilename)

	// Сохраняем оригинальный файл
	originalFile, err := os.Create(originalPath)
	if err != nil {
		return nil, fmt.Errorf("failed to create file: %w", err)
	}
	defer originalFile.Close()

	written, err := io.Copy(originalFile, file)
	if err != nil {
		os.Remove(originalPath)
		return nil, fmt.Errorf("failed to save file: %w", err)
	}

	// Получаем размеры оригинального изображения
	imgFile, err := os.Open(originalPath)
	if err != nil {
		os.Remove(originalPath)
		return nil, fmt.Errorf("failed to open saved file: %w", err)
	}
	defer imgFile.Close()

	img, _, err := decodeImage(imgFile)
	if err != nil {
		os.Remove(originalPath)
		return nil, fmt.Errorf("failed to decode image: %w", err)
	}

	bounds := img.Bounds()
	origWidth := bounds.Dx()
	origHeight := bounds.Dy()

	// Генерируем превью
	previewFilename := fmt.Sprintf("preview_%s.jpg", uniqueFilename)
	previewPath := filepath.Join(u.previewDir, previewFilename)

	_, _, err = u.imageService.GeneratePreview(originalPath, previewPath, u.maxPreviewW, u.maxPreviewH)
	if err != nil {
		os.Remove(originalPath)
		return nil, fmt.Errorf("failed to generate preview: %w", err)
	}

	// Создаем сущность фотографии
	photo := &entity.Photo{
		Filename:     filename,
		OriginalPath: originalPath,
		PreviewPath:  previewPath,
		Size:         written,
		Width:        origWidth,
		Height:       origHeight,
		CreatedAt:    time.Now(),
	}

	// Сохраняем в БД
	if err := u.repo.Create(photo); err != nil {
		os.Remove(originalPath)
		os.Remove(previewPath)
		return nil, fmt.Errorf("failed to save to database: %w", err)
	}

	return photo, nil
}

// ListPhotos возвращает список всех фотографий
func (u *photoUsecase) ListPhotos() ([]*entity.Photo, error) {
	return u.repo.GetAll()
}

// DeletePhoto удаляет фотографию и связанные файлы
func (u *photoUsecase) DeletePhoto(id int64) error {
	// Получаем информацию о фотографии
	photo, err := u.repo.GetByID(id)
	if err != nil {
		return fmt.Errorf("failed to get photo: %w", err)
	}
	if photo == nil {
		return fmt.Errorf("photo not found")
	}

	// Удаляем файлы
	if err := os.Remove(photo.OriginalPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove original file: %w", err)
	}
	if err := os.Remove(photo.PreviewPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove preview file: %w", err)
	}

	// Удаляем из БД
	if err := u.repo.Delete(id); err != nil {
		return fmt.Errorf("failed to delete from database: %w", err)
	}

	return nil
}

// decodeImage декодирует изображение из файла
func decodeImage(file *os.File) (image.Image, string, error) {
	// Пробуем декодировать как JPEG
	img, err := jpeg.Decode(file)
	if err == nil {
		return img, "jpeg", nil
	}

	// Если не JPEG, пробуем PNG
	file.Seek(0, 0)
	img, err = png.Decode(file)
	if err == nil {
		return img, "png", nil
	}

	return nil, "", fmt.Errorf("unsupported image format")
}
