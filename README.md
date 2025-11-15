# Photo Gallery API

REST API фотогалереи на Go с использованием SQLite. Поддерживает загрузку изображений, генерацию превью, просмотр списка фотографий и удаление файлов.

## Архитектура

Приложение построено на принципах Clean Architecture с разделением на слои:
- **entity** - доменные сущности
- **repository** - слой доступа к данным
- **service** - сервисы (обработка изображений)
- **usecase** - бизнес-логика
- **app** - HTTP handlers и роутинг

## Установка и запуск

```bash
# Установка зависимостей
go mod download

# Сборка приложения
go build -o photo_gallery .

# Запуск сервера
./photo_gallery
```

Сервер запустится на порту 8080.

## Переменные окружения

- `PORT` - порт сервера
- `DB_PATH` - путь к файлу БД
- `UPLOAD_DIR` - директория для загруженных файлов
- `PREVIEW_DIR` - директория для превью

## API Endpoints

### Загрузка фотографии

**POST** `/photos`

Загружает фотографию и автоматически создает превью.

**Request:**
- Content-Type: `multipart/form-data`
- Поле формы: `photo`

**Поддерживаемые форматы:** JPG, JPEG, PNG

**Response:** `201 Created`
```json
{
  "id": 1,
  "filename": "photo.jpg",
  "original_path": "uploads/1234567890_photo.jpg",
  "preview_path": "previews/preview_1234567890_photo.jpg",
  "size": 102400,
  "width": 1920,
  "height": 1080,
  "created_at": "2024-01-01T12:00:00Z"
}
```

### Получение списка фотографий

**GET** `/photos`

Возвращает список всех загруженных фотографий.

**Response:** `200 OK`
```json
[
  {
    "id": 1,
    "filename": "photo.jpg",
    "original_path": "uploads/1234567890_photo.jpg",
    "preview_path": "previews/preview_1234567890_photo.jpg",
    "size": 102400,
    "width": 1920,
    "height": 1080,
    "created_at": "2024-01-01T12:00:00Z"
  }
]
```

### Удаление фотографии

**DELETE** `/photos/{id}`

Удаляет фотографию и связанные файлы.

**Response:** `200 OK`
```json
{
  "message": "Photo deleted successfully"
}
```

**Ошибки:**
- `404 Not Found` - фотография не найдена
- `400 Bad Request` - неверный ID

## Примеры использования

### Загрузка фотографии с помощью curl

```bash
curl -X POST http://localhost:8080/photos \
  -F "photo=@/path/to/photo.jpg"
```

### Получение списка фотографий

```bash
curl http://localhost:8080/photos
```

### Удаление фотографии

```bash
curl -X DELETE http://localhost:8080/photos/1
```

## Запуск через Docker

### Docker Compose

```bash
# Запуск сервиса
make docker-up
# или
docker-compose up -d

# Просмотр логов
make docker-logs
# или
docker-compose logs -f

# Остановка сервиса
make docker-down
# или
docker-compose down
```

### Docker

```bash
# Сборка образа
make docker-build
# или
docker build -t photo_gallery .

# Запуск контейнера
docker run -d \
  -p 8080:8080 \
  -v $(pwd)/data:/data \
  -e DB_PATH=/data/photos.db \
  -e UPLOAD_DIR=/data/uploads \
  -e PREVIEW_DIR=/data/previews \
  photo_gallery
```

## Тестирование

```bash
# Запуск всех тестов
make test
# или
go test ./... -v

# Запуск тестов с покрытием
make test-coverage
# или
go test ./... -cover

# Генерация HTML отчета о покрытии
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out -o coverage.html
```

## Makefile команды

```bash
make help          # Показать все доступные команды
make build          # Собрать приложение
make run            # Собрать и запустить
make test           # Запустить тесты
make test-coverage  # Тесты с покрытием
make clean          # Очистить артефакты
make deps           # Установить зависимости
make fmt            # Форматировать код
make lint           # Проверить код линтером
make docker-build   # Собрать Docker образ
make docker-up      # Запустить через docker-compose
make docker-down    # Остановить docker-compose
make docker-logs    # Просмотр логов
```
