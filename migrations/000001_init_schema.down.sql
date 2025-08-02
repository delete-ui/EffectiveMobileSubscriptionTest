-- Удаляем индексы
DROP INDEX IF EXISTS idx_services_active;
DROP INDEX IF EXISTS idx_services_service_type_id;
DROP INDEX IF EXISTS idx_services_user_id;

-- Удаляем основную таблицу сервисов
DROP TABLE IF EXISTS services;

-- Удаляем таблицу типов сервисов
DROP TABLE IF EXISTS service_types;

-- Удаляем таблицу пользователей
DROP TABLE IF EXISTS users;