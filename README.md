# Сервис заказов

REST API на Go. Считает сумму заказа в копейках и хранит историю статусов.
Заказы хранятся в памяти и пропадают при перезапуске.

## Запуск

Нужен Go 1.22 или новее. Запустите сервер из корня проекта.

```bash
go run ./cmd/api
```

По умолчанию сервер слушает порт 8080. Адрес можно изменить через `HTTP_ADDR`.

## Проверка

Откройте [Swagger UI](http://localhost:8080/swagger/index.html) или создайте заказ во втором терминале.

```bash
orders=http://localhost:8080/api/v1/orders
curl -H 'Content-Type: application/json' \
  -d '{"items":[{"name":"Чай","quantity":2,"price":15000}]}' "$orders"
```

Проверьте сумму (`total_price` = 30000) и статус (`new`). У первого заказа после запуска `id` равен 1.
Если получили другой `id`, подставьте его в обе команды.

```bash
curl -X PATCH -H 'Content-Type: application/json' \
  -d '{"status":"processing"}' "$orders/1/status"
curl "$orders/1/history"
```

В истории должны быть две записи — `new` и `processing`.

Запустить тесты можно командой `go test ./...`.
