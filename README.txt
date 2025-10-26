# OrderService

Микросервис для управления заказами с использованием event-driven архитектуры. Проект реализует обработку заказов через NATS Streaming с кэшированием в памяти и персистентным хранением в PostgreSQL.

## Технологии

- **Go 1.24** - основной язык разработки
- **PostgreSQL 15** - реляционная база данных
- **NATS Streaming** - брокер сообщений для event-driven архитектуры
- **Docker & Docker Compose** - контейнеризация и оркестрация
- **HTML/CSS/JavaScript** - веб-интерфейс

## Быстрый старт

### 1. Клонирование репозитория

git clone https://github.com/ApolloBeauty/OrderService.git
cd OrderService

### 2. Запуск проекта

docker-compose up -d

### 3. Добавление тестовых данных

docker-compose run --rm publisher

Publisher отправит 4 тестовых заказа в систему.

### 4. Открытие веб-интерфейса

Перейдите в браузере в localhost