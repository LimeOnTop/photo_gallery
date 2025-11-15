package entity

import "time"

// Photo представляет сущность фотографии в системе
type Photo struct {
	ID           int64     `json:"id"`
	Filename     string    `json:"filename"`
	OriginalPath string    `json:"original_path"`
	PreviewPath  string    `json:"preview_path"`
	Size         int64     `json:"size"`
	Width        int       `json:"width"`
	Height       int       `json:"height"`
	CreatedAt    time.Time `json:"created_at"`
}
