# MAX Go Bot with MySQL

Это Telegram-бот, который позволит повысить уровень знаний в кибербезопасности.

## Стек

- Go 1.24.4
- MySQL 8.0
- Docker
- Docker Compose

## 🗂 Структура проекта

```text
.
├── Dockerfile              # Сборка Go-приложения в контейнер
├── docker-compose.yml      # Запуск бота + MySQL
├── go.mod / go.sum         # Управление зависимостями
├── main.go                 # Точка входа
├── myapp_dump.sql          # Дамп БД
├── .env                    # 🔒 Переменные окружения (не в Git!)
│
├── db/                     # Работа с базой данных
│   ├── db.go               # Инициализация подключения
│   ├── articles.go         # CRUD-операции по статьям и прогрессу
│   └── test.go             # Вспомогательные функции для тестов
│
├── callbacks/              # Обработка callback-запросов
│   └── callback.go
│
├── keyboards/              # Генерация inline-клавиатур
│   └── keyboard.go
│
└── README.md               # Эта документация
```

## Запуск локально

### Требования

- Docker
- Docker Compose

### Команды для запуска

#### 1. Клонировать репозиторий

```bash
git clone https://github.com/ваш-аккаунт/ваш-репозиторий.git
cd ваш-репозиторий
```
#### 2. Запустить с помощью Docker Compose
```bash
docker-compose up --build
```
#### 3. Остановить
```bash
docker-compose down

```
#### Или с удалением volumes
```bush
docker-compose down -v
```
#### Пример запуска через командную строку
```bush 
docker build -t max_go .
```

# Начало работы с ботом
```
/start
```
