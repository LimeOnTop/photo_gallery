package app

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"photo_gallery/usecase"
	"strconv"
	"strings"
)

// Handler обрабатывает HTTP запросы
type Handler struct {
	photoUsecase usecase.PhotoUsecase
}

// NewHandler создает новый экземпляр обработчика
func NewHandler(photoUsecase usecase.PhotoUsecase) *Handler {
	return &Handler{
		photoUsecase: photoUsecase,
	}
}

// ErrorResponse представляет структуру ответа с ошибкой
type ErrorResponse struct {
	Error string `json:"error"`
}

// UploadPhoto обрабатывает загрузку фотографии
func (h *Handler) UploadPhoto(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Парсим multipart form
	err := r.ParseMultipartForm(10 << 20) // 10 MB
	if err != nil {
		respondError(w, http.StatusBadRequest, fmt.Sprintf("Failed to parse form: %v", err))
		return
	}

	// Получаем файл из формы
	file, header, err := r.FormFile("photo")
	if err != nil {
		respondError(w, http.StatusBadRequest, fmt.Sprintf("Failed to get file: %v", err))
		return
	}
	defer file.Close()

	// Проверяем тип файла
	filename := header.Filename
	if !isImageFile(filename) {
		respondError(w, http.StatusBadRequest, "File must be an image (jpg, jpeg, png)")
		return
	}

	// Загружаем фотографию через use case
	photo, err := h.photoUsecase.UploadPhoto(filename, file)
	if err != nil {
		log.Printf("Error uploading photo: %v", err)
		respondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to upload photo: %v", err))
		return
	}

	respondJSON(w, http.StatusCreated, photo)
}

// ListPhotos обрабатывает запрос списка фотографий
func (h *Handler) ListPhotos(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	photos, err := h.photoUsecase.ListPhotos()
	if err != nil {
		log.Printf("Error listing photos: %v", err)
		respondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to list photos: %v", err))
		return
	}

	respondJSON(w, http.StatusOK, photos)
}

// DeletePhoto обрабатывает удаление фотографии
func (h *Handler) DeletePhoto(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Извлекаем ID из пути
	path := strings.TrimPrefix(r.URL.Path, "/photos/")
	id, err := strconv.ParseInt(path, 10, 64)
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid photo ID")
		return
	}

	// Удаляем фотографию через use case
	err = h.photoUsecase.DeletePhoto(id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			respondError(w, http.StatusNotFound, "Photo not found")
			return
		}
		log.Printf("Error deleting photo: %v", err)
		respondError(w, http.StatusInternalServerError, fmt.Sprintf("Failed to delete photo: %v", err))
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "Photo deleted successfully"})
}

// isImageFile проверяет, является ли файл изображением
func isImageFile(filename string) bool {
	idx := strings.LastIndex(filename, ".")
	if idx == -1 {
		return false
	}
	ext := strings.ToLower(filename[idx:])
	return ext == ".jpg" || ext == ".jpeg" || ext == ".png"
}

// respondJSON отправляет JSON ответ
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Error encoding JSON response: %v", err)
	}
}

// respondError отправляет JSON ответ с ошибкой
func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, ErrorResponse{Error: message})
}
