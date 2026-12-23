# Order Service

HTTP-сервис для создания и просмотра заказов, изменения их статусов и получения истории статусов. Данные хранятся в PostgreSQL, фоновые уведомления обрабатываются пулом воркеров

## Требования

- Go версии, совместимой с `go.mod` (Go 1.26 или новее)
- Docker Compose
- свободный порт PostgreSQL `5432` и HTTP-порт `8080` (либо другие значения через переменные окружения)

## Запуск PostgreSQL

Compose-файл инициализирует PostgreSQL и применяет миграцию при первом создании каталога данных:

```bash
cd internal/repository/memory
docker compose up -d --wait
```

При стандартных значениях будут созданы база `app_db`, пользователь `admin` и пароль `secretpassword`. Для подключения приложения укажите DSN:

```bash
export DATABASE_URL='postgres://admin:secretpassword@localhost:5432/app_db?sslmode=disable'
```

Запуск миграции выполняется скриптом из `internal/repository/memory/docker-entrypoint-initdb.d` только при первичной инициализации PostgreSQL:

```bash
cd internal/repository/memory
docker compose down -v
docker compose up -d --wait
```

`docker compose down -v` - удалить контейнер PostgreSQL

## Запуск приложения

Из корня проекта `kr2` скопируйте шаблон окружения и запустите приложение:

```bash
cp template.env .env
set -a
. ./.env
set +a
go run ./cmd/api
```

`template.env` содержит настройки приложения и значения по умолчанию. Проверьте и при необходимости измените `DATABASE_URL` перед запуском. HTTP-сервер по умолчанию слушает `:8080`; Swagger UI доступен по адресу `http://localhost:8080/swagger/index.html`.


## Тесты и проверки

Для полной проверки нужна БД, нужно запустить тестовую базу и указать в `TEST_DATABASE_URL`:

```bash
cd internal/repository/memory
docker compose up -d --wait
cd ../../..
export TEST_DATABASE_URL='postgres://admin:secretpassword@localhost:5432/app_db?sslmode=disable'
go test ./... -count=1
go test -race ./... -count=1
go vet ./...
go build ./...
```
