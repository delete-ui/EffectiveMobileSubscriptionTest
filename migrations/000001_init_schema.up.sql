CREATE TABLE IF NOT EXISTS users (
                                     id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL
    );

INSERT INTO users (id, name)
VALUES ('60601fee-2bf1-4721-ae6f-7636e79a0cba', 'test_user')
ON CONFLICT (id) DO NOTHING;

-- Таблица типов сервисов
CREATE TABLE service_types (
                               id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                               name VARCHAR(255) NOT NULL UNIQUE
);

-- Основная таблица сервисов
CREATE TABLE services (
                          id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                          service_type_id UUID NOT NULL REFERENCES service_types(id),
                          price INTEGER NOT NULL CHECK (price > 0),
                          user_id UUID NOT NULL REFERENCES users(id),
                          start_date TIMESTAMPTZ NOT NULL,
                          end_date TIMESTAMPTZ
);

-- Индексы для ускорения запросов
CREATE INDEX idx_services_user_id ON services(user_id);
CREATE INDEX idx_services_service_type_id ON services(service_type_id);

