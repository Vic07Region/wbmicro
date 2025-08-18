-- Основная таблица заказов
CREATE TABLE IF NOT EXISTS orders (
    order_uid VARCHAR(64) PRIMARY KEY,
    track_number VARCHAR(100) NOT NULL UNIQUE,
    entry VARCHAR(10) NOT NULL,
    locale CHAR(2),                      -- en, ru, итд.
    internal_signature TEXT NOT NULL DEFAULT '',
    customer_id VARCHAR(100),
    delivery_service VARCHAR(100),
    shardkey VARCHAR(10),
    sm_id INT,
    date_created TIMESTAMPTZ NOT NULL,
    oof_shard VARCHAR(10)
    );

-- Таблица доставки (1:1 с заказом)
CREATE TABLE IF NOT EXISTS deliveries (
      order_uid VARCHAR(64) PRIMARY KEY REFERENCES orders(order_uid) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    phone VARCHAR(20) NOT NULL,
    zip VARCHAR(20) NOT NULL,
    city VARCHAR(100) NOT NULL,
    address TEXT NOT NULL,
    region VARCHAR(100),
    email VARCHAR(255)
    );

-- Таблица оплаты (1:1 с заказом)
CREATE TABLE IF NOT EXISTS payments (
    order_uid VARCHAR(64) PRIMARY KEY REFERENCES orders(order_uid) ON DELETE CASCADE,
    transaction VARCHAR(255) NOT NULL UNIQUE,
    request_id VARCHAR(255),
    currency CHAR(3) NOT NULL,            -- (USD, EUR, RUB)
    provider VARCHAR(50) NOT NULL,
    amount BIGINT NOT NULL,               -- в минимальных единицах (копейки/центы)
    payment_dt BIGINT NOT NULL,           -- Unix timestamp
    bank VARCHAR(50),
    delivery_cost BIGINT NOT NULL,
    goods_total BIGINT NOT NULL,
    custom_fee BIGINT NOT NULL DEFAULT 0
    );

-- Таблица товаров (1:N с заказом)
CREATE TABLE IF NOT EXISTS items (
    id BIGSERIAL PRIMARY KEY,
    order_uid VARCHAR(64) NOT NULL REFERENCES orders(order_uid) ON DELETE CASCADE,
    chrt_id BIGINT NOT NULL,
    track_number VARCHAR(100) NOT NULL,
    price BIGINT NOT NULL,
    rid VARCHAR(255) UNIQUE,
    name VARCHAR(255) NOT NULL,
    sale SMALLINT NOT NULL,
    size VARCHAR(20),
    total_price BIGINT NOT NULL,
    nm_id BIGINT NOT NULL,
    brand VARCHAR(100),
    status SMALLINT NOT NULL
    );

-- Индексы
CREATE INDEX IF NOT EXISTS idx_orders_date_created ON orders(date_created DESC);
CREATE INDEX IF NOT EXISTS idx_orders_customer ON orders(customer_id);
CREATE INDEX IF NOT EXISTS idx_items_order ON items(order_uid);
CREATE INDEX IF NOT EXISTS idx_items_nm_id ON items(nm_id);
CREATE INDEX IF NOT EXISTS idx_items_brand ON items(brand);


-- ✅ Проверка: вывести список таблиц
\echo '=== Список таблиц после инициализации ==='
\dt