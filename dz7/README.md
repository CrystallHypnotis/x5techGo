Для запуска сервиса:

```bash
go mod download
go generate ./...
go run ./cmd/orders
```

Сервер запускается на `http://127.0.0.1:8080`
Swagger UI доступен на `http://127.0.0.1:8080/swagger/index.html`
