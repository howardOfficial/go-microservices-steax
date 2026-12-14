-- =====================================================================
-- Steax: database-per-service bootstrap.
--
-- Выполняется один раз официальным образом postgres при первом старте
-- (монтируется в /docker-entrypoint-initdb.d). Создаёт восемь изолированных
-- БД и схему, которой владеет каждый сервис.
--
-- Принцип: один общий движок PostgreSQL — одна БД на сервис.
-- Ни один сервис никогда не читает таблицы соседа.
-- =====================================================================

-- ---------------------------------------------------------------------
-- 1. auth-service — аккаунты и роли
-- ---------------------------------------------------------------------
CREATE DATABASE auth_db;
\connect auth_db

CREATE TABLE users (
    id            UUID PRIMARY KEY,
    username      TEXT NOT NULL UNIQUE,
    email         TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role          TEXT NOT NULL DEFAULT 'player'
                  CHECK (role IN ('player', 'developer', 'moderator')),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ---------------------------------------------------------------------
-- 2. store-catalog-service — витрина игр, сборки, модерация
-- ---------------------------------------------------------------------
CREATE DATABASE catalog_db;
\connect catalog_db

CREATE TABLE games (
    id                 UUID PRIMARY KEY,
    developer_id       UUID NOT NULL,
    title              TEXT NOT NULL,
    description        TEXT NOT NULL DEFAULT '',
    genre              TEXT NOT NULL DEFAULT '',
    price_cents        BIGINT NOT NULL DEFAULT 0 CHECK (price_cents >= 0),
    status             TEXT NOT NULL DEFAULT 'draft'
                       CHECK (status IN ('draft', 'pending', 'approved', 'rejected')),
    moderation_comment TEXT NOT NULL DEFAULT '',
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_games_status ON games (status, created_at DESC);
CREATE INDEX idx_games_developer ON games (developer_id);

CREATE TABLE builds (
    id         UUID PRIMARY KEY,
    game_id    UUID NOT NULL REFERENCES games (id) ON DELETE CASCADE,
    version    TEXT NOT NULL,
    changelog  TEXT NOT NULL DEFAULT '',
    url        TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_builds_game ON builds (game_id, created_at DESC);

-- ---------------------------------------------------------------------
-- 3. order-service — покупки и история заказов
-- ---------------------------------------------------------------------
CREATE DATABASE order_db;
\connect order_db

CREATE TABLE orders (
    id            UUID PRIMARY KEY,
    user_id       UUID NOT NULL,
    game_id       UUID NOT NULL,
    game_title    TEXT NOT NULL,
    developer_id  UUID NOT NULL,
    price_cents   BIGINT NOT NULL,
    status        TEXT NOT NULL DEFAULT 'paid',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_orders_user ON orders (user_id, created_at DESC);
CREATE INDEX idx_orders_developer ON orders (developer_id, created_at DESC);

-- ---------------------------------------------------------------------
-- 4. billing-wallet-service — внутренний кошелёк
-- ---------------------------------------------------------------------
CREATE DATABASE wallet_db;
\connect wallet_db

CREATE TABLE wallets (
    user_id       UUID PRIMARY KEY,
    balance_cents BIGINT NOT NULL DEFAULT 0 CHECK (balance_cents >= 0),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE transactions (
    id            UUID PRIMARY KEY,
    user_id       UUID NOT NULL,
    kind          TEXT NOT NULL CHECK (kind IN ('topup', 'debit', 'payout', 'revenue')),
    amount_cents  BIGINT NOT NULL,
    ref           TEXT NOT NULL DEFAULT '',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_transactions_user ON transactions (user_id, created_at DESC);

-- ---------------------------------------------------------------------
-- 5. library-service — библиотека игр и время в игре
-- ---------------------------------------------------------------------
CREATE DATABASE library_db;
\connect library_db

CREATE TABLE library_entries (
    user_id          UUID NOT NULL,
    game_id          UUID NOT NULL,
    game_title       TEXT NOT NULL,
    granted_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    playtime_seconds BIGINT NOT NULL DEFAULT 0,
    PRIMARY KEY (user_id, game_id)
);

-- ---------------------------------------------------------------------
-- 6. social-service — друзья, отзывы, репорты
-- ---------------------------------------------------------------------
CREATE DATABASE social_db;
\connect social_db

CREATE TABLE friend_requests (
    id           UUID PRIMARY KEY,
    from_user_id UUID NOT NULL,
    to_user_id   UUID NOT NULL,
    status       TEXT NOT NULL DEFAULT 'pending'
                 CHECK (status IN ('pending', 'accepted', 'rejected')),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (from_user_id, to_user_id)
);

CREATE INDEX idx_friend_requests_to ON friend_requests (to_user_id, status);

CREATE TABLE friends (
    user_id    UUID NOT NULL,
    friend_id  UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, friend_id)
);

CREATE INDEX idx_friends_user ON friends (user_id);

CREATE TABLE reviews (
    id         UUID PRIMARY KEY,
    game_id    UUID NOT NULL,
    user_id    UUID NOT NULL,
    rating     SMALLINT NOT NULL CHECK (rating BETWEEN 1 AND 5),
    body       TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (game_id, user_id)
);

CREATE INDEX idx_reviews_game ON reviews (game_id, created_at DESC);

CREATE TABLE reports (
    id          UUID PRIMARY KEY,
    reporter_id UUID NOT NULL,
    target_type TEXT NOT NULL CHECK (target_type IN ('review', 'user')),
    target_id   UUID NOT NULL,
    reason      TEXT NOT NULL,
    status      TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'resolved')),
    resolution  TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    resolved_at TIMESTAMPTZ
);

CREATE INDEX idx_reports_status ON reports (status, created_at DESC);

-- ---------------------------------------------------------------------
-- 7. notification-service — уведомления
-- ---------------------------------------------------------------------
CREATE DATABASE notification_db;
\connect notification_db

CREATE TABLE notifications (
    id          UUID PRIMARY KEY,
    user_id     UUID NOT NULL,
    type        TEXT NOT NULL,
    message     TEXT NOT NULL,
    target_type TEXT,
    target_id   UUID,
    is_read     BOOLEAN NOT NULL DEFAULT FALSE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_notifications_user ON notifications (user_id, created_at DESC);

-- ---------------------------------------------------------------------
-- 8. api-gateway
-- ---------------------------------------------------------------------
-- Шлюз сегодня stateless, но для него зарезервирована изолированная БД
-- (будущие rate-limiter-счётчики, API-ключи, метаданные сессий), чтобы
-- правило database-per-service соблюдалось для всех восьми сервисов.
-- Таблиц пока не требуется.
CREATE DATABASE gateway_db;
\connect gateway_db

CREATE TABLE api_clients (
    id         UUID PRIMARY KEY,
    name       TEXT NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Возврат к maintenance-БД для чистого выхода psql.
\connect postgres
