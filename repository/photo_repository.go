package repository

import (
	"database/sql"
	"photo_gallery/entity"
)

// PhotoRepository определяет интерфейс для работы с фотографиями в БД
type PhotoRepository interface {
	Create(photo *entity.Photo) error
	GetByID(id int64) (*entity.Photo, error)
	GetAll() ([]*entity.Photo, error)
	Delete(id int64) error
}

// photoRepository реализация репозитория для SQLite
type photoRepository struct {
	db *sql.DB
}

// NewPhotoRepository создает новый экземпляр репозитория
func NewPhotoRepository(db *sql.DB) PhotoRepository {
	return &photoRepository{db: db}
}

// Create сохраняет новую фотографию в БД
func (r *photoRepository) Create(photo *entity.Photo) error {
	query := `INSERT INTO photos (filename, original_path, preview_path, size, width, height, created_at) 
	          VALUES (?, ?, ?, ?, ?, ?, ?) RETURNING id`

	err := r.db.QueryRow(
		query,
		photo.Filename,
		photo.OriginalPath,
		photo.PreviewPath,
		photo.Size,
		photo.Width,
		photo.Height,
		photo.CreatedAt,
	).Scan(&photo.ID)

	return err
}

// GetByID получает фотографию по ID
func (r *photoRepository) GetByID(id int64) (*entity.Photo, error) {
	photo := &entity.Photo{}
	query := `SELECT id, filename, original_path, preview_path, size, width, height, created_at 
	          FROM photos WHERE id = ?`

	err := r.db.QueryRow(query, id).Scan(
		&photo.ID,
		&photo.Filename,
		&photo.OriginalPath,
		&photo.PreviewPath,
		&photo.Size,
		&photo.Width,
		&photo.Height,
		&photo.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return photo, nil
}

// GetAll получает все фотографии
func (r *photoRepository) GetAll() ([]*entity.Photo, error) {
	query := `SELECT id, filename, original_path, preview_path, size, width, height, created_at 
	          FROM photos ORDER BY created_at DESC`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var photos []*entity.Photo
	for rows.Next() {
		photo := &entity.Photo{}
		err := rows.Scan(
			&photo.ID,
			&photo.Filename,
			&photo.OriginalPath,
			&photo.PreviewPath,
			&photo.Size,
			&photo.Width,
			&photo.Height,
			&photo.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		photos = append(photos, photo)
	}

	return photos, rows.Err()
}

// Delete удаляет фотографию из БД
func (r *photoRepository) Delete(id int64) error {
	query := `DELETE FROM photos WHERE id = ?`
	_, err := r.db.Exec(query, id)
	return err
}

// InitSchema создает таблицу photos в БД
func InitSchema(db *sql.DB) error {
	query := `CREATE TABLE IF NOT EXISTS photos (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		filename TEXT NOT NULL,
		original_path TEXT NOT NULL,
		preview_path TEXT NOT NULL,
		size INTEGER NOT NULL,
		width INTEGER NOT NULL,
		height INTEGER NOT NULL,
		created_at DATETIME NOT NULL
	)`

	_, err := db.Exec(query)
	return err
}
