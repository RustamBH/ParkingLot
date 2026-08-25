-- init.sql
-- Расширение PostGIS для гео-поиска
CREATE EXTENSION IF NOT EXISTS postgis;

-- Зоны парковок
CREATE TABLE parking_zones (
    id          BIGSERIAL PRIMARY KEY,
    name        VARCHAR(255) NOT NULL,
    address     TEXT,
    latitude    DOUBLE PRECISION NOT NULL,
    longitude   DOUBLE PRECISION NOT NULL,
    total_spots INT NOT NULL DEFAULT 0,
    free_spots  INT NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Индекс для PostGIS гео-поиска
CREATE INDEX idx_parking_zones_location ON parking_zones
    USING GIST (geography(ST_MakePoint(longitude, latitude)));

-- Билеты
CREATE TABLE tickets (
    id           BIGSERIAL PRIMARY KEY,
    number       VARCHAR(64) NOT NULL UNIQUE,
    parking_id   BIGINT NOT NULL REFERENCES parking_zones(id),
    plate_number VARCHAR(20) NOT NULL,
    entry_time   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    exit_time    TIMESTAMPTZ,
    rate_type    VARCHAR(20) NOT NULL DEFAULT 'daily',
    total_cost   DECIMAL(10, 2) NOT NULL DEFAULT 0,
    is_active    BOOLEAN NOT NULL DEFAULT true,
    photo_url    TEXT,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Индексы для билетов
CREATE INDEX idx_tickets_plate_number ON tickets(plate_number);
CREATE INDEX idx_tickets_parking_id ON tickets(parking_id);
CREATE INDEX idx_tickets_is_active ON tickets(is_active) WHERE is_active = true;
CREATE INDEX idx_tickets_created_at ON tickets(created_at DESC);

-- Тарифы
CREATE TABLE parking_rates (
    id            BIGSERIAL PRIMARY KEY,
    parking_id    BIGINT NOT NULL REFERENCES parking_zones(id),
    rate_type     VARCHAR(20) NOT NULL, -- minute, hourly, daily, nightly
    rate_per_unit DECIMAL(10, 2) NOT NULL,
    unit          VARCHAR(20) DEFAULT 'rub',
    is_active     BOOLEAN NOT NULL DEFAULT true,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at    TIMESTAMPTZ
);

-- Индексы для тарифов
CREATE INDEX idx_rates_parking_id ON parking_rates(parking_id);
CREATE INDEX idx_rates_active ON parking_rates(parking_id, rate_type, is_active) WHERE is_active = true AND deleted_at IS NULL;

-- Фото с камер
CREATE TABLE camera_photos (
    id           BIGSERIAL PRIMARY KEY,
    ticket_id    BIGINT NOT NULL REFERENCES tickets(id) ON DELETE CASCADE,
    camera_id    VARCHAR(64) NOT NULL,
    photo_url    TEXT NOT NULL,
    captured_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Индексы для фото
CREATE INDEX idx_camera_photos_ticket_id ON camera_photos(ticket_id);

-- События (для Kafka)
CREATE TABLE events (
    id         BIGSERIAL PRIMARY KEY,
    type       VARCHAR(20) NOT NULL, -- entry, exit, photo, payment
    payload    JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Индексы для событий
CREATE INDEX idx_events_type ON events(type);
CREATE INDEX idx_events_created_at ON events(created_at DESC);

-- Вставка тестовых данных
INSERT INTO parking_zones (name, address, latitude, longitude, total_spots, free_spots) VALUES
('Парковка Центр', 'ул. Ленина, 1', 55.7558, 37.6173, 500, 500),
('Парковка Север', 'ул. Мира, 15', 55.7700, 37.6200, 300, 300),
('Парковка Юг', 'ул. Гагарина, 10', 55.7400, 37.6000, 400, 400);

-- Тестовые тарифы
INSERT INTO parking_rates (parking_id, rate_type, rate_per_unit, unit) VALUES
(1, 'minute', 0.50, 'rub'),
(1, 'hourly', 50.00, 'rub'),
(1, 'daily', 500.00, 'rub'),
(1, 'nightly', 300.00, 'rub'),
(2, 'minute', 0.30, 'rub'),
(2, 'hourly', 40.00, 'rub'),
(2, 'daily', 400.00, 'rub'),
(2, 'nightly', 250.00, 'rub'),
(3, 'minute', 0.40, 'rub'),
(3, 'hourly', 45.00, 'rub'),
(3, 'daily', 450.00, 'rub'),
(3, 'nightly', 280.00, 'rub');
