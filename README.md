# GOTRIX

Инструмент для автоматизации настройки и запуска Matrix (Synapse) с помощью CLI. Цель проекта — упростить установку и конфигурацию Matrix-сервера, включая опции для S3-хранилища, TURN-сервера и кастомных Docker-сборок.

## Возможности

- Интерактивный CLI на Go для настройки Synapse.
- Генерация конфигураций для Docker Compose и Dockerfile.
- Поддержка выбора хранилища (локальное или S3).
- Настройка TURN-сервера для звонков.
- Простая интеграция с кастомными плагинами.

# Структура проекта

├── cli/ # Исходники CLI-приложения на Go
│ ├── cmd/ # Точка входа для bubbletea
│ │ └── root.go
│ ├── internal/ # Бизнес-логика CLI
│ │ ├── config/ # Модели конфигурации (Go-структуры)
│ │ │ └── config.go
│ │ ├── generator/ # Код для генерации конфигов из шаблонов
│ │ │ └── generator.go
│ │ └── deployer/ # Логика запуска docker-compose / k8s
│ │ └── deploy.go
│ └── main.go # main()
│
├── templates/ # Шаблоны конфигов (Go text/template)
│ ├── synapse/
│ │ └── homeserver.yaml.tmpl
│ ├── coturn/
│ │ └── turnserver.conf.tmpl
│ └── docker/
│ └── docker-compose.yml.tmpl
│
├── configs/ # Сгенерированные файлы (не хранятся в git, в .gitignore)
│ ├── synapse/
│ ├── coturn/
│ └── docker/
│
├── dockerfiles/ # Dockerfile'ы для кастомных сборок
│ ├── synapse.Dockerfile
│ ├── coturn.Dockerfile
│ └── postgres.Dockerfile
│
├── scripts/ # Bash/Go скрипты для CI/CD, тестов
│ └── setup.sh
