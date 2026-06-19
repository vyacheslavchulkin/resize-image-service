# Сервис изменения размера изображений

Высокопроизводительный HTTP-сервис для изменения размера изображений с кэшированием и поддержкой различных форматов запросов.

## Установка

### Требования

- Go 1.25 или выше
- libvips (библиотека для обработки изображений)

### Установка libvips

**Ubuntu/Debian:**
```bash
sudo apt-get install libvips-dev
```

**macOS:**
```bash
brew install vips
```

**CentOS/RHEL:**
```bash
sudo yum install vips-devel
```

### Сборка проекта

```bash
git clone https://github.com/vyacheslavchulkin/resize-image-service.git
cd resize-image-service
go build -o resize-service ./cmd/app/
```

## Запуск

### Базовый запуск

```bash
./resize-service
```

Сервер запустится на порту `8080` по умолчанию.

### Конфигурация через переменные окружения

| Переменная | Описание | По умолчанию |
|------------|----------|--------------|
| `PORT` | Порт сервера | `8080` |
| `STORAGE_DIR` | Директория с изображениями | `./storage` |
| `CACHE_SIZE_MB` | Размер кэша в MB | `1024` |
| `MAX_WIDTH` | Максимальная ширина изображения | `1000` |
| `MAX_HEIGHT` | Максимальная высота изображения | `3000` |
| `PREVIEW_WIDTH` | Ширина превью | `500` |
| `PREVIEW_HEIGHT` | Высота превью | `500` |
| `THUMBNAIL_WIDTH` | Ширина миниатюры | `200` |
| `THUMBNAIL_HEIGHT` | Высота миниатюры | `147` |

### Пример запуска с настройками

```bash
PORT=9000 \
STORAGE_DIR=/var/images \
CACHE_SIZE_MB=2048 \
MAX_WIDTH=4000 \
./resize-service
```

## API Endpoints

### Изменение размера изображений

#### Форматы запросов

1. **По ширине**: `/i/w{width}/{path_to_image}`
   ```bash
   curl http://localhost:8080/i/w200/sample.jpg
   ```

2. **По высоте**: `/i/h{height}/{path_to_image}`
   ```bash
   curl http://localhost:8080/i/h300/sample.jpg
   ```

3. **По ширине и высоте**: `/i/{width}x{height}/{path_to_image}`
   ```bash
   curl http://localhost:8080/i/800x600/sample.jpg
   ```

4. **Превью** (использует настройки из конфига): `/i/preview/{path_to_image}`
   ```bash
   curl http://localhost:8080/i/preview/sample.jpg
   ```

5. **Миниатюра** (использует настройки из конфига): `/i/thumbnail/{path_to_image}`
   ```bash
   curl http://localhost:8080/i/thumbnail/sample.jpg
   ```

#### Параметры

- `{width}` - желаемая ширина в пикселях (1 - MAX_WIDTH)
- `{height}` - желаемая высота в пикселях (1 - MAX_HEIGHT)
- `{path_to_image}` - путь к изображению относительно STORAGE_DIR

#### Ответы

- **200 OK** - изображение успешно обработано
- **304 Not Modified** - изображение не изменилось (ETag match)
- **400 Bad Request** - неверные параметры запроса
- **404 Not Found** - изображение не найдено
- **500 Internal Server Error** - ошибка обработки изображения

#### Заголовки ответа

```
Content-Type: image/jpeg
Cache-Control: public, max-age=86400, immutable
Content-Length: 12345
ETag: "a1b2c3d4e5f6..."
```

### Health Check

```bash
curl http://localhost:8080/health
```

**Ответы:**
- `200 OK` - сервис работает нормально
- `503 Service Unavailable` - сервис нездоров (проблемы с хранилищем)

### Robots.txt

```bash
curl http://localhost:8080/robots.txt
```

Возвращает стандартный robots.txt с запретом индексации.

### Прямой доступ к файлам

Изображения из STORAGE_DIR доступны по пути `/files/`:

```bash
curl http://localhost:8080/files/sample.jpg
```

## Архитектура

```
┌─────────────┐
│   Client    │
└──────┬──────┘
       │
       ▼
┌─────────────┐      ┌──────────────┐
│   Router    │──────│  Middleware  │
│             │      │   (Logger)   │
└──────┬──────┘      └──────────────┘
       │
       ▼
┌─────────────┐
│  Handler    │
│  (Resize)   │
└──────┬──────┘
       │
       ▼
┌─────────────┐      ┌──────────────┐
│  Service    │──────│   Cache      │
│  (Resize)   │      │ (Ristretto)  │
└──────┬──────┘      └──────────────┘
       │
       ▼
┌─────────────┐
│ Repository  │
│ (FileStore) │
└─────────────┘
```

## Кэширование

Сервис использует Ristretto cache для хранения измененных изображений:

- **Алгоритм ETag**: основан на метаданных (путь, размеры, время модификации файла)
- **Управление памятью**: автоматическая eviction по размеру
- **Потокобезопасность**: полная поддержка concurrent access

## Безопасность

### Защита от Path Traversal

Сервис блокирует попытки доступа к файлам вне STORAGE_DIR:

```bash
# Будет заблокировано (404)
curl http://localhost:8080/i/w200/../../../etc/passwd

# Будет заблокировано (404)
curl http://localhost:8080/i/w200//etc/passwd
```

### Валидация параметров

- Проверка диапазонов ширины и высоты
- Отклонение отрицательных значений
- Проверка существования файла перед обработкой

## Логирование

Формат логов:

```
{IP} "{METHOD} {PATH}" {STATUS_CODE} {DURATION} "{USER_AGENT}"
```

Пример:

```
192.168.1.100 "GET /i/w200/sample.jpg" 200 15.234ms "Mozilla/5.0..."
```

## Graceful Shutdown

Сервис корректно обрабатывает сигналы завершения:

- **SIGINT** (Ctrl+C)
- **SIGTERM** (docker stop, systemctl stop)

При получении сигнала:
1. Прекращается прием новых запросов
2. Текущие запросы завершаются (таймаут 5 секунд)
3. Освобождаются ресурсы
4. Сервер останавливается

## Производительность

### Рекомендации

1. **Кэш**: Настройте `CACHE_SIZE_MB` под доступную RAM
2. **Таймауты**: Adjust ReadTimeout/WriteTimeout под ваши нужды
3. **Concurrency**: libvips эффективно использует многопоточность
4. **CDN**: Используйте CDN для кэширования ответов на edge

### Бенчмарки

Типичная производительность:
- Первое обращение: ~50-200ms (зависит от размера изображения)
- Повторное обращение: ~1-5ms (из кэша)
- Память на изображение: ~размер изображения в байтах

## Разработка

### Структура проекта

```
├── cmd/app/
│   └── main.go              # Точка входа
├── internal/
│   ├── config/              # Конфигурация
│   ├── errors/              # Ошибки
│   ├── handler/             # HTTP handlers
│   ├── middleware/          # Middleware (логгер)
│   ├── model/               # Модели данных
│   ├── repository/          # Работа с файловой системой
│   └── service/             # Бизнес-логика
├── storage/                 # Директория с изображениями
├── go.mod
└── go.sum
```

### Добавление новых функций

1. **Новый формат размера**: Добавьте case в `handler/resize.go`
2. **Новое хранилище**: Реализуйте `FileStoreInterface` в `repository/`
3. **Новый middleware**: Создайте в `middleware/` и добавьте в цепочку

### Тестирование

```bash
# Запуск тестов
go test ./...

# Проверка формата кода
go fmt ./...

# Линтер
golangci-lint run
```

## Docker (опционально)

Создайте `Dockerfile`:

```dockerfile
FROM golang:1.25-alpine AS builder

RUN apk add --no-cache vips-dev build-base

WORKDIR /app
COPY . .
RUN go build -o resize-service ./cmd/app/

FROM alpine:latest
RUN apk add --no-cache vips
WORKDIR /app
COPY --from=builder /app/resize-service .
COPY --from=builder /app/storage ./storage

EXPOSE 8080
CMD ["./resize-service"]
```

Сборка и запуск:

```bash
docker build -t resize-service .
docker run -p 8080:8080 -v $(pwd)/storage:/app/storage resize-service
```

## Troubleshooting

### Проблема: libvips not found

**Решение**: Установите libvips-dev для вашей ОС (см. раздел Installation)

### Проблема: Out of memory

**Решение**: Уменьшите `CACHE_SIZE_MB` или увеличьте доступную RAM

### Проблема: Slow first request

**Решение**: Это нормально - первое изображение загружается и обрабатывается. Последующие запросы будут быстрыми благодаря кэшу.

### Проблема: Permission denied

**Решение**: Проверьте права доступа к STORAGE_DIR

```bash
chmod -R 755 /path/to/storage
chown -R $USER:$USER /path/to/storage
```

## Лицензия

MIT License
