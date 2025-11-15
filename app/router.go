package app

import (
	"net/http"
)

// Router настраивает маршруты приложения
type Router struct {
	handler *Handler
}

// NewRouter создает новый роутер
func NewRouter(handler *Handler) *Router {
	return &Router{
		handler: handler,
	}
}

// SetupRoutes настраивает все маршруты
func (r *Router) SetupRoutes() http.Handler {
	mux := http.NewServeMux()

	// Маршруты для работы с фотографиями
	mux.HandleFunc("/photos", func(w http.ResponseWriter, req *http.Request) {
		switch req.Method {
		case http.MethodPost:
			r.handler.UploadPhoto(w, req)
		case http.MethodGet:
			r.handler.ListPhotos(w, req)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/photos/", r.handler.DeletePhoto)

	return mux
}
