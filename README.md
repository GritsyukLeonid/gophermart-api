# Гофермарт

HTTP API накопительной системы лояльности. Точка входа находится в `cmd/gophermart`. Команды выполняются из корня проекта.

## Запуск

Нужны Go версии из go.mod, PostgreSQL и внешний сервис начислений из задания Практикума. Для локального запуска базы можно использовать Docker Compose.

```bash
docker compose up -d --wait postgres
export DATABASE_URI='postgres://gophermart:local@localhost:5433/gophermart?sslmode=disable'
export RUN_ADDRESS=':8080'
export ACCRUAL_SYSTEM_ADDRESS='http://localhost:8081'
go run ./cmd/gophermart
```

При отдельной установке Compose используйте `docker-compose`. Сервис начислений запускается отдельно. При его недоступности заказы остаются в очереди. Если у рабочей копии недоступны метаданные Git, добавьте `-buildvcs=false` после `go run`, `go test` или `go build`.

| Переменная | Флаг | Назначение |
|---|---|---|
| RUN_ADDRESS | -a | Адрес сервера, по умолчанию :8080 |
| DATABASE_URI | -d | Строка подключения PostgreSQL |
| ACCRUAL_SYSTEM_ADDRESS | -r | Базовый URL начислений, по умолчанию http://localhost:8081 |

Непустые переменные окружения имеют приоритет. При запуске сервер применяет встроенный SQL из `internal/repository/migrations/001_init.up.sql`. Нужны права создания таблиц и индексов. Обратная миграция удаляет данные и автоматически не запускается.

## Проверка вручную

```bash
base=http://localhost:8080/api/user
jar=$(mktemp)
curl -i -c "$jar" -H 'Content-Type: application/json' -d '{"login":"alice","password":"example"}' "$base/register"
curl -i -b "$jar" -H 'Content-Type: text/plain' -d '12345678903' "$base/orders"
curl -i -b "$jar" "$base/orders"
curl -i -b "$jar" "$base/balance"
curl -i -b "$jar" -H 'Content-Type: application/json' -d '{"order":"2377225624","sum":0.5}' "$base/balance/withdraw"
curl -i -b "$jar" "$base/withdrawals"
```

Первый приём заказа возвращает 202. До начисления достаточной суммы списание вернёт 402. Для повторного входа замените register на login. Для проверки успешного начисления нужен заказ, известный внешнему сервису.

## Устройство

- `cmd/gophermart` связывает зависимости. При SIGTERM или Ctrl+C фоновый процесс останавливается, HTTP-сервер получает до десяти секунд для завершения запросов.
- `internal/handlers` связывает семь маршрутов с методами сервиса и переводит доменные ошибки в HTTP-коды. Структуры ответов и ошибки описаны в `internal/model`.
- `internal/middleware` проверяет подпись cookie, обрабатывает gzip и журналирует длительность запросов. Лимит распакованного тела составляет 1 МиБ. Cookie действует сутки, ключ создаётся при запуске. После перезапуска потребуется войти заново.
- `internal/service` проверяет пароль через bcrypt (до 72 байт), номера заказов через `internal/luhn` и положительность суммы. Номера хранятся строками, включая ведущие нули.
- `internal/repository` хранит пользователей, заказы и списания. Уникальный ключ номера защищает от повторной регистрации. При конфликте владельца возвращается 409, при повторе владельцем 200.
- `internal/worker` выбирает ожидающие заказы из PostgreSQL, переносит следующую проверку на три секунды и обращается к `internal/accrual`. При 204 заказ остаётся в очереди, при 429 опрос приостанавливается на Retry-After. REGISTERED отображается как PROCESSING. После перезапуска очередь сохраняется.

## Согласованность баланса

Суммы проходят через json.Number и PostgreSQL NUMERIC без округления через float64. Запрос Apply обновляет только NEW и PROCESSING. Через RETURNING начисление попадает в баланс один раз. Для PROCESSED без суммы баланс сохраняется.

При списании условие UPDATE проверяет остаток под блокировкой строки пользователя. Только успешный UPDATE передаёт данные для INSERT в историю. Оба действия выполняются одной атомарной SQL-командой.

## Проверки

```bash
go vet ./...
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
```

Для интеграционных тестов нужна база с правом создания схем. Каждый тест создаёт собственную схему и удаляет её при завершении. Сквозной тест поднимает локальные HTTP-серверы для API и имитации начислений. Отдельно проверяются два одновременных списания и повторная обработка начисления.

```bash
GOPHERMART_TEST_DSN="$DATABASE_URI" go test -count=1 -coverprofile=integration.out ./...
go tool cover -func=integration.out
```
