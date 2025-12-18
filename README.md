# 🌍 GeoIP Service - Сервис геолокации/IP-аналитики

Высокопроизводительный сервис для определения геолокации по IP-адресу на основе MaxMind GeoLite2/GeoIP2 с поддержкой gRPC и REST API, кешированием в Redis.

## 🚀 Возможности

- ✅ Определение геолокации по IP (страна, город, координаты)
- ✅ Информация о провайдере и ASN
- ✅ Кеширование результатов в Redis
- ✅ gRPC API для высокопроизводительных запросов
- ✅ REST API для простой интеграции
- ✅ Docker контейнеризация
- ✅ Автоматическое обновление БД MaxMind
- ✅ Health check endpoints
- ✅ Graceful shutdown

## 📋 Требования

- Go 1.21+
- Redis (опционально, для кеширования)
- MaxMind лицензионный ключ (бесплатный, требуется регистрация)
- Docker и Docker Compose (для контейнеризации)

## 🔧 Установка

### 1. Клонирование репозитория

```bash
git clone <repository-url>
cd my-rentesy
```

### 2. Установка зависимостей

```bash
make install-deps
# или
go mod download
```

### 3. Получение MaxMind лицензионного ключа

1. Зарегистрируйтесь на [MaxMind](https://www.maxmind.com/)
2. Получите лицензионный ключ в разделе "Manage License Keys"
3. Скачайте базы данных:

```bash
make download-db MAXMIND_LICENSE_KEY=your_key_here
```

### 4. Настройка конфигурации

Скопируйте пример конфигурации:

```bash
cp config.yaml.example config.yaml
```

Или используйте переменные окружения (см. `.env.example`).

## 🏃 Запуск

### Локальный запуск

```bash
# Сборка и запуск
make run

# Или вручную
go build -o bin/server ./cmd/server
./bin/server
```

### Docker Compose

```bash
# Запуск всех сервисов
make docker-up

# Остановка
make docker-down
```

## 📡 API Использование

### REST API

#### Получение геолокации по IP

```bash
curl http://localhost:8080/api/v1/ip/8.8.8.8
```

Ответ:
```json
{
  "ip": "8.8.8.8",
  "country": {
    "code": "US",
    "name": "United States"
  },
  "city": {
    "name": "Mountain View"
  },
  "location": {
    "latitude": 37.386,
    "longitude": -122.0838
  },
  "timezone": "America/Los_Angeles"
}
```

#### Массовый запрос

```bash
curl -X POST http://localhost:8080/api/v1/ip/batch \
  -H "Content-Type: application/json" \
  -d '{"ips": ["8.8.8.8", "1.1.1.1"]}'
```

#### Health Check

```bash
curl http://localhost:8080/health
```

### gRPC API

Используя `grpcurl`:

```bash
# Установка grpcurl
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest

# Запрос
grpcurl -plaintext -d '{"ip":"8.8.8.8"}' localhost:9090 geoip.v1.GeoIPService/LookupIP
```

## ⚙️ Конфигурация

### Переменные окружения

- `GEOIP_SERVER_GRPC_PORT` - порт gRPC сервера (по умолчанию: 9090)
- `GEOIP_SERVER_HTTP_PORT` - порт HTTP сервера (по умолчанию: 8080)
- `GEOIP_MAXMIND_CITY_DB_PATH` - путь к City БД
- `GEOIP_MAXMIND_ASN_DB_PATH` - путь к ASN БД
- `GEOIP_REDIS_ADDR` - адрес Redis (по умолчанию: localhost:6379)
- `GEOIP_REDIS_PASSWORD` - пароль Redis
- `GEOIP_REDIS_DB` - номер БД Redis (по умолчанию: 0)
- `GEOIP_CACHE_TTL_HOURS` - TTL кеша в часах (по умолчанию: 24)
- `GEOIP_LOG_LEVEL` - уровень логирования (debug, info, warn, error)
- `GEOIP_LOG_FORMAT` - формат логов (json, text)

## 🧪 Тестирование

```bash
# Запуск тестов
make test

# С покрытием
go test -v -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## 📦 Структура проекта

```
my-rentesy/
├── cmd/server/          # Точка входа приложения
├── internal/
│   ├── config/         # Конфигурация
│   ├── geoip/          # Сервис геолокации
│   ├── cache/          # Redis кеш
│   ├── grpc/           # gRPC сервер
│   └── rest/           # REST Gateway
├── api/proto/          # Proto схемы
├── pkg/models/         # Модели данных
├── docker/             # Docker файлы
└── data/               # MaxMind БД (не в git)
```

## 🔄 Обновление БД MaxMind

Базы данных MaxMind обновляются еженедельно. Для обновления:

```bash
make update-db MAXMIND_LICENSE_KEY=your_key_here
```

После обновления перезапустите сервис.

## 📝 Makefile команды

- `make install-deps` - установка зависимостей
- `make proto` - генерация gRPC кода
- `make build` - сборка приложения
- `make run` - запуск приложения
- `make test` - запуск тестов
- `make download-db` - скачивание БД MaxMind
- `make update-db` - обновление БД MaxMind
- `make docker-build` - сборка Docker образа
- `make docker-up` - запуск Docker контейнеров
- `make docker-down` - остановка контейнеров
- `make clean` - очистка артефактов сборки

## 🐛 Troubleshooting

### Ошибка подключения к Redis

Сервис продолжит работу без Redis, но без кеширования. Убедитесь, что Redis запущен:

```bash
docker-compose up redis
```

### Ошибка открытия MaxMind БД

Убедитесь, что файлы БД скачаны и находятся в правильной директории:

```bash
ls -lh data/*.mmdb
```

### Порт уже занят

Измените порты в конфигурации или переменных окружения.

## 📄 Лицензия

MIT

## 🤝 Вклад

Приветствуются pull requests и issues!

## 📧 Контакты

Для вопросов и предложений создайте issue в репозитории.

