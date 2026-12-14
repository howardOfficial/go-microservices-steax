# Steax — 8 микросервисов на Go

Образовательный, production-ориентированный backend игровой платформы
(аналог Steam), собранный как **восемь независимых Go-микросервисов** за единым
API Gateway. Каждый сервис следует Clean Architecture, владеет собственной
изолированной БД (database-per-service) и общается с соседями по синхронному
**gRPC**, внешнему **HTTP/REST** и асинхронным **событиям в RabbitMQ**.

> Фронтенда нет — чистый JSON REST API. Внешний трафик идёт через шлюз,
> быстрые внутренние вызoves — по gRPC, события покупок/модерации — через RabbitMQ.
> Кэш каталога и онлайн-статусы игроков живут в Redis.

## Архитектура

```
                         ┌─────────────────────────┐
    клиент ─── HTTP ───► │    api-gateway  :8080   │
                         │  JWT-валидация + роли   │
                         │  reverse proxy (chi)    │
                         └────────────┬────────────┘
              инъекция X-User-ID / X-User-Role
        ┌────────────┬───────────────┼───────────────┬──────────────┐
        ▼            ▼               ▼               ▼              ▼
  auth-service  store-catalog   order-service   library-service social-service
    :8081         :8082           :8083            :8085           :8086
                gRPC :9082          │ gRPC :9084       ▲              │
                    ▲               ▼                  │              │
                    │        billing-wallet :8084      │   Redis :6379
                    │            gRPC :9084            │  (presence)
                    │               │                  │              │
                    │               └───────┬──────────┴──────┬───────┘
                    │                       │     RabbitMQ    │
                    │                       │   (события)     │
                    │                       ▼                 ▼
                    │             notification-service     Redis :6379
                    │                  :8087              (кэш каталога)
                    │                       │
        └───────────┴───────────────────────┴──────────────┐
                                     │                     │
                          ┌──────────▼──────────┐   RabbitMQ :5672
                          │   PostgreSQL 16     │
                          │ 8 изолированных БД  │
                          └─────────────────────┘
```

- **api-gateway** — единственная точка входа снаружи. Публичные эндпоинты
  проксируются без авторизации; для защищённых шлюз проверяет
  `Authorization: Bearer <token>`, извлекает `sub` и `role` из JWT и
  форвардит запрос с доверенными заголовками `X-User-ID` и `X-User-Role`.
- Все downstream-сервисы доверяют `X-User-ID`/`X-User-Role` и повторно JWT не проверяют.
- **order-service** по gRPC спрашивает цену в store-catalog и списывает деньги
  в billing-wallet, затем публикует событие `game.purchased` в RabbitMQ.
- **library-service** и **notification-service** (и сам billing-wallet)
  подписываются на события и реагируют асинхронно.

## Сервисы

| Сервис | Порт | gRPC | БД | Ответственность |
| --- | --- | --- | --- | --- |
| `api-gateway` | 8080 | — | `gateway_db` (резерв) | Reverse proxy, JWT, роли, `X-User-ID`/`X-User-Role` |
| `auth-service` | 8081 | — | `auth_db` | Регистрация, логин, выдача JWT, роли |
| `store-catalog-service` | 8082 | 9082 | `catalog_db` | Витрина игр, сборки разработчиков, модерация (PostgreSQL + Redis) |
| `order-service` | 8083 | — | `order_db` | Оформление покупок и история заказов |
| `billing-wallet-service` | 8084 | 9084 | `wallet_db` | Кошелёк: пополнение, списание, выплаты разработчикам |
| `library-service` | 8085 | — | `library_db` | Библиотека игр и учёт времени в игре |
| `social-service` | 8086 | — | `social_db` | Друзья, заявки, онлайн-статус (Redis), отзывы и репорты |
| `notification-service` | 8087 | — | `notification_db` | Мгновенные уведомления (покупка, модерация, бан, жалобы) |

Каждый Go-модуль лежит в `services/<name>` в стандартной раскладке Clean Architecture:

```
cmd/server/main.go            # composition root / wiring зависимостей
internal/domain/              # сущности, DTO, интерфейсы (repository + usecase)
internal/usecase/             # бизнес-логика
internal/repository/          # персистентность PostgreSQL (database/sql + pgx)
internal/delivery/http/       # HTTP-хендлеры, роутинг, JSON
internal/config/              # конфигурация из окружения
internal/client/              # gRPC/HTTP-клиенты соседних сервисов (order-service)
internal/mq/                  #.publisher/consumer событий RabbitMQ
internal/grpcserver/          # gRPC-серверы (catalog, wallet)
```

## Роли

| Роль | Кто | Возможности |
| --- | --- | --- |
| `player` | Игрок | Покупает игры, пополняет кошелёк, играет из библиотеки, добавляет друзей, пишет отзывы и кидает репорты |
| `developer` | Разработчик | Загружает игры и сборки в каталог, настраивает цены/скидки, смотрит статистику продаж, запрашивает выплаты |
| `moderator` | Модератор | Одобряет/отклоняет игры перед публикацией, разбирает жалобы, банит нарушителей, удаляет токсичные отзывы |

Роль кладётся в JWT (`role` claim) при логине, шлюз проверяет её на
developer/moderator-маршрутах и пробрасывает downstream как `X-User-Role`.

## Стек и архитектура

- **Язык и запуск:** Go 1.22, Docker + Docker Compose (единый запуск всех 8 сервисов).
- **Общение сервисов:**
  - HTTP REST (внешний API через шлюз) + Swagger-описание маршрутов в README;
  - gRPC — быстрые внутренние вызовы (`order → store-catalog` — цена,
    `order → billing-wallet` — списание), контракты в `proto/`;
  - RabbitMQ (topic exchange `steax.events`) — асинхронные события:
    `game.purchased`, `game.moderated`, `user.banned`, `friend.requested`.
- **Базы данных:** у каждого сервиса своя изолированная БД
  (PostgreSQL — основные данные; Redis — кэш каталога и онлайн-статусы).

## Сценарий покупки игры

1. Игрок жмёт «Купить» → запрос с JWT-токеном идёт через API Gateway в **Order Service**.
2. Order Service по **gRPC** проверяет цену в **Store Catalog** и списывает
   деньги в **Billing & Wallet** (gRPC `Debit`).
3. После оплаты Order Service публикует событие `game.purchased` в **RabbitMQ** →
   **Library Service** выдаёт игру, **Billing & Wallet** начисляет разработчику
   долю выручки, а **Notification Service** шлёт уведомление о покупке.

## Публичный API (через шлюз `http://localhost:8080`)

### Auth — auth-service

| Метод | Путь | Auth | Описание |
| --- | --- | --- | --- |
| POST | `/register` | public | Аккаунт `{username,email,password,role?}` (`player`/`developer`) |
| POST | `/login` | public | `{username,password}` → `{token,user}` |
| GET | `/me` | protected | Профиль текущего пользователя |

### Каталог — store-catalog-service

| Метод | Путь | Auth | Описание |
| --- | --- | --- | --- |
| GET | `/games` | public | Одобренные игры (кэш Redis) |
| GET | `/games/{id}` | public | Одна игра |
| POST | `/games` | developer | Создать `{title,description,genre,price_cents}` |
| POST | `/games/{id}/submit` | developer | Отправить на модерацию |
| POST | `/games/{id}/builds` | developer | Загрузить сборку `{version,changelog,url}` |
| GET | `/my/games` | developer | Свои игры (включая черновики) |
| GET | `/moderation-queue` | moderator | Очередь на модерацию |
| POST | `/games/{id}/moderation` | moderator | `{action:approve\|reject, comment}` |

### Заказы — order-service

| Метод | Путь | Auth | Описание |
| --- | --- | --- | --- |
| POST | `/orders` | protected | Купить `{game_id}` |
| GET | `/orders` | protected | История покупок |
| GET | `/orders/{id}` | protected | Один заказ |
| GET | `/sales/stats` | developer | Статистика продаж своих игр |

### Кошелёк — billing-wallet-service

| Метод | Путь | Auth | Описание |
| --- | --- | --- | --- |
| GET | `/wallet` | protected | Баланс |
| POST | `/wallet/topup` | protected | Пополнить `{amount_cents}` |
| GET | `/wallet/transactions` | protected | История операций |
| POST | `/wallet/payout` | developer | Выплата разработчику `{amount_cents}` |

### Библиотека — library-service

| Метод | Путь | Auth | Описание |
| --- | --- | --- | --- |
| GET | `/library` | protected | Игры пользователя |
| GET | `/library/{game_id}/playtime` | protected | Время в игре |
| POST | `/library/{game_id}/playtime` | protected | Увеличить `{seconds}` |

### Соцсеть — social-service

| Метод | Путь | Auth | Описание |
| --- | --- | --- | --- |
| GET | `/friends` | protected | Список друзей |
| POST | `/friends/requests` | protected | Заявка `{to_user_id}` |
| GET | `/friends/requests` | protected | Входящие заявки |
| POST | `/friends/requests/{id}/accept` `/reject` | protected | Принять/отклонить |
| DELETE | `/friends/{user_id}` | protected | Удалить из друзей |
| POST | `/presence/heartbeat` | protected | Онлайн-статус (Redis, TTL 60s) |
| GET | `/presence/{user_id}` | public | Онлайн ли игрок |
| POST | `/games/{id}/reviews` | protected | Отзыв `{rating,body}` |
| GET | `/games/{id}/reviews` | public | Отзывы на игру |
| DELETE | `/reviews/{id}` | protected/moderator | Удалить отзыв |
| POST | `/reports` | protected | Репорт `{target_type,target_id,reason}` |
| GET | `/reports` | moderator | Очередь жалоб |
| POST | `/reports/{id}/resolve` | moderator | `{action:dismiss\|delete_review\|ban_user}` |

### Уведомления — notification-service

| Метод | Путь | Auth | Описание |
| --- | --- | --- | --- |
| GET | `/notifications` | protected | Уведомления `X-User-ID` |
| POST | `/notifications/{id}/read` | protected | Пометить прочитанным |
| POST | `/internal/notifications` | internal | Создать событие (вызывается сервисами напрямую) |

## Запуск (Docker)

Требования: Docker + Docker Compose v2.

```bash
# 1. Сгенерировать gRPC-стабы (нужен protoc + protoc-gen-go + protoc-gen-go-grpc)
make proto

# 2. Поднять всё: PostgreSQL (8 БД создаёт init-scripts/01-init-dbs.sql),
#    Redis, RabbitMQ и восемь сервисов
docker compose up --build
```

Шлюз доступен на `http://localhost:8080`, панель RabbitMQ — на `http://localhost:15672`.

### Smoke test

```bash
# 1. регистрация игрока
curl -s -X POST http://localhost:8080/register \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","email":"alice@example.com","password":"secret123"}'

# 2. логин → токен
TOKEN=$(curl -s -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","password":"secret123"}' | jq -r .token)

# 3. каталог игр
curl -s http://localhost:8080/games

# 4. пополнить кошелёк
curl -s -X POST http://localhost:8080/wallet/topup \
  -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"amount_cents":5000}'

# 5. купить игру (game_id берём из каталога)
curl -s -X POST http://localhost:8080/orders \
  -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"game_id":"<GAME_ID>"}'

# 6. библиотека и уведомления
curl -s http://localhost:8080/library -H "Authorization: Bearer $TOKEN"
curl -s http://localhost:8080/notifications -H "Authorization: Bearer $TOKEN"
```

Сброс всего (БД и тома):

```bash
docker compose down -v
```

## Локальный запуск одного сервиса

Каждый сервис — независимый Go-модуль, склеенный корневым `go.work`:

```bash
cd services/auth-service
DATABASE_URL="postgres://postgres:postgres@localhost:5432/auth_db?sslmode=disable" \
JWT_SECRET="dev-secret" go run ./cmd/server
```

### Переменные окружения

| Переменная | Сервис | По умолчанию |
| --- | --- | --- |
| `PORT` | все | свой порт сервиса |
| `DATABASE_URL` | stateful-сервисы | локальный DSN своей БД |
| `JWT_SECRET` | auth-service, api-gateway | `dev-secret-change-me` |
| `JWT_EXPIRATION_HOURS` | auth-service | `24` |
| `*_SERVICE_URL` | api-gateway | `http://localhost:<port>` |
| `CATALOG_GRPC_ADDR` | order-service | `localhost:9082` |
| `WALLET_GRPC_ADDR` | order-service | `localhost:9084` |
| `RABBITMQ_URL` | order, catalog, social, wallet, library, notification | `amqp://guest:guest@localhost:5672/` |
| `REDIS_ADDR` | store-catalog, social | `localhost:6379` |

## Структура проекта

```
steax-go/
├── docker-compose.yml
├── go.work                       # Go workspace: 8 сервисов + proto-модуль
├── Makefile                      # make proto / tidy / up / smoke
├── init-scripts/
│   └── 01-init-dbs.sql           # создаёт 8 изолированных БД + схемы
├── proto/
│   ├── go.mod                    # модуль github.com/steax/proto
│   ├── catalog/v1/catalog.proto  # gRPC-контракт каталога
│   └── wallet/v1/wallet.proto    # gRPC-контракт кошелька
└── services/
    ├── api-gateway/
    ├── auth-service/
    ├── store-catalog-service/
    ├── order-service/
    ├── billing-wallet-service/
    ├── library-service/
    ├── social-service/
    └── notification-service/
```

## Дизайн-решения

- **Database-per-service.** Один PostgreSQL-контейнер, восемь изолированных БД.
  Сервисы никогда не читают таблицы соседа; кросс-сервисные данные
  получаются по gRPC/HTTP или доставляются событиями.
- **Синхронный gRPC внутри, события между.** Покупка — транзакционный
  грабёж по gRPC (цена + списание), а выдача игры, выплата разработчику и
  уведомления — best-effort события в RabbitMQ: сбой потребителя не ломает оплату.
- **Граница доверия на шлюзе.** JWT проверяется один раз; downstream доверяет
  `X-User-ID`/`X-User-Role`. Шлюз всегда вырезает клиентские значения этих заголовков.
- **Роли в JWT.** `role` попадает в токен при логине; шлюз режет
  developer/moderator-маршруты, сервисы дополнительно проверяют роль для защиты вглубь.
- **Redis для горячего.** Список одобренных игр кэшируется на 60 секунд,
  онлайн-статус игрока — ключ с TTL 60 секунд (heartbeat держит его живым).
- **Сырой SQL, без ORM.** Тонкие репозитории поверх `database/sql` с драйвером `pgx`.
- **Clean Architecture.** Доменные интерфейсы держат слой usecase независимым
  от HTTP, gRPC и PostgreSQL; каждый слой подменяем и покрывается unit-тестами.

## Схемы событий RabbitMQ

Topic exchange: `steax.events`.

| Routing key | Publisher | Consumer(ы) | Payload |
| --- | --- | --- | --- |
| `game.purchased` | order-service | library, billing-wallet, notification | `{type,order_id,user_id,game_id,game_title,developer_id,price_cents,ts}` |
| `game.moderated` | store-catalog-service | notification | `{type,game_id,developer_id,title,decision,ts}` |
| `user.banned` | social-service | notification | `{type,target_user_id,reason,ts}` |
| `friend.requested` | social-service | notification | `{type,user_id,target_user_id,ts}` |
