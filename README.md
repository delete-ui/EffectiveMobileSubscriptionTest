Для запуска сервиса - docker-compose up --build

Для запуска локально - cmd\server\main.go

в строке: cfg, err := config.LoadConfigs("prod.yaml", "./configs")
Замените "prod.yaml" на "local.yaml", предварительно запустив сервис postgres в docker-compose

Так как по условиям тз, пользователи вне зоны моей ответственности, для тестовых запросов был создан пользователь с uuid - “60601fee-2bf1-4721-ae6f-7636e79a0cba”