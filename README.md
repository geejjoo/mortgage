# Ипотечный калькулятор

Сервис для расчета параметров ипотеки с использованием чистой архитектуры на Golang.

## Функциональность

Сервис рассчитывает следующие параметры ипотеки:
- Процентная ставка (8%, 9%, 10% в зависимости от программы)
- Сумма кредита
- Аннуитетный ежемесячный платеж
- Переплата за весь срок кредита
- Дата последнего платежа

## Программы кредитования

1. **Программа для корпоративных клиентов** - 8% годовых
2. **Военная ипотека** - 9% годовых
3. **Базовая программа** - 10% годовых

Минимальный первоначальный взнос: 20% от стоимости объекта.

## Формулы расчета

### Ежемесячный платеж
Используется аннуитетная формула:
```
PM = S * (G * (1 + G)^T) / ((1 + G)^T - 1)
```

Где:
- `PM` – размер ежемесячного платежа
- `S` – сумма ипотечной задолженности
- `G` – ежемесячная процентная ставка (годовая ставка / 12 / 100)
- `T` – количество месяцев

### Переплата
```
Переплата = (Ежемесячный платеж × Количество месяцев) - Сумма кредита
```

## API Endpoints

### POST /execute
Расчет ипотеки.

**Запрос:**
```json
{
    "object_cost": 5000000,
    "initial_payment": 1000000,
    "months": 240,
    "program": {
        "salary": true
    }
}
```

**Ответ:**
```json
{
    "result": {
        "params": {
            "object_cost": 5000000,
            "initial_payment": 1000000,
            "months": 240
        },
        "program": {
            "salary": true
        },
        "aggregates": {
            "rate": 8,
            "loan_sum": 4000000,
            "monthly_payment": 33458,
            "overpayment": 4029920,
            "last_payment_date": "2044-02-18"
        }
    }
}
```

### GET /cache
Получение всех рассчитанных ипотек из кэша.

**Ответ:**
```json
[
    {
        "id": 0,
        "params": {
            "object_cost": 5000000,
            "initial_payment": 1000000,
            "months": 240
        },
        "program": {
            "salary": true
        },
        "aggregates": {
            "rate": 8,
            "loan_sum": 4000000,
            "monthly_payment": 33458,
            "overpayment": 4029920,
            "last_payment_date": "2044-02-18"
        }
    }
]
```

## Архитектура

Проект построен по принципам чистой архитектуры:

- **Modules** - модели, интерфейсы и константы
- **Service** - бизнес-логика с расчетами и in-memory хранилищем
- **Transport** - HTTP handlers, middleware и маршрутизация
- **Bootstrap** - инициализация приложения
- **Config** - конфигурация приложения

## Установка и запуск

### Локальный запуск

1. Клонируйте репозиторий:
```bash
git clone <repository-url>
cd mortgage-calculator
```

2. Установите зависимости:
```bash
go mod download
```

3. Запустите сервер:
```bash
make run
```

### Docker

1. Соберите образ:
```bash
make docker-build
```

2. Запустите контейнер:
```bash
make docker-run
```

3. Остановите контейнер:
```bash
make docker-stop
```

## Тестирование

Запуск тестов:
```bash
make test
```

Запуск линтера:
```bash
make lint
```

Полная проверка (тесты + линтер + сборка):
```bash
make all
```

## Конфигурация

Конфигурация хранится в файле `config.yml`:
```yaml
server:
  port: 8080
  host: "0.0.0.0"
  read_timeout: 30
  write_timeout: 30

database:
  host: "localhost"
  port: 5432
  user: "postgres"
  password: "password"
  name: "mortgage_calculator"

cache:
  type: "memory"
  ttl: 3600
  max_size: 1000
```

Также поддерживается использование переменных окружения через файл `env.example`.

## Завендоренные зависимости

Проект использует завендоренные зависимости для обеспечения стабильности и независимости от внешних репозиториев. Все зависимости находятся в папке `vendor/`.

### Управление зависимостями

```bash
# Завендорить зависимости
make vendor

# Обновить и завендорить зависимости
make vendor-update
```

### Команды с завендоренными зависимостями

```bash
# Тестирование
make test
make test-coverage

# Сборка
make build   
make run

# Docker
make docker-build
```

## Покрытие тестами

Проект имеет покрытие unit-тестами >80%.

## Линтер

Проект проходит проверку golangci-lint с конфигурацией, указанной в `.golangci.yml`.

## Примеры использования

Подключен swagger - http://localhost:8080/swagger/#/

### Тестирование API

```bash
# Расчет ипотеки
curl -X POST http://localhost:8080/execute \
  -H "Content-Type: application/json" \
  -d '{
    "object_cost": 5000000,
    "initial_payment": 1000000,
    "months": 240,
    "program": {
      "salary": true
    }
  }'

# Получение кэша
curl -X GET http://localhost:8080/cache
```

## Структура проекта

```
mortgage-calculator/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── bootstrap/
│   │   └── bootstrap.go
│   ├── config/
│   │   └── config.go
│   ├── modules/
│   │   ├── mortgage.go
│   │   ├── errors.go
│   │   └── interfaces.go
│   ├── service/
│   │   └── mortgage.go
│   └── transport/
│       ├── handlers.go
│       └── router.go
├── pkg/
│   ├── cache/
│   │   ├── memory.go
│   │   └── memory_test.go
│   └── calculator/
│       ├── mortgage.go
│       └── mortgage_test.go
├── config.yml
├── Dockerfile
├── Makefile
├── go.mod
├── go.sum
├── .golangci.yml
└── README.md
``` 