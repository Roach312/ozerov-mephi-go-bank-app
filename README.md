# Банковский REST API (Go)

Многослойный REST API банковского сервиса на Go 1.23: пользователи, счета,
карты, переводы, кредиты с графиком платежей, аналитика, интеграции с ЦБ РФ
(ключевая ставка по SOAP) и SMTP. Запускается одной командой через Docker
Compose — локально устанавливать Go и PostgreSQL не нужно.

## Возможности

- Регистрация и аутентификация (JWT, HS256, 24 часа), пароли — bcrypt.
- Счета (только RUB): создание, пополнение, списание, переводы между счетами.
- Виртуальные карты: номер по алгоритму Луна, номер и срок шифруются PGP,
  CVV хешируется bcrypt, HMAC-SHA256 для контроля целостности, расшифровка
  только для владельца, оплата картой.
- Кредиты: аннуитетный расчёт по ставке ЦБ РФ + маржа банка, график платежей.
- Шедулер: каждые 12 часов списывает платежи; при нехватке средств начисляет
  штраф +10% и отправляет уведомление на email.
- Аналитика: доходы/расходы по месяцам, кредитная нагрузка, прогноз баланса
  (до 365 дней).

## Запуск

```bash
cp .env.example .env
docker compose up --build
```

API доступен на `http://localhost:8080`, PostgreSQL — на `localhost:5432`.
Схема БД (с расширением `pgcrypto`) применяется автоматически при старте,
PGP-ключ генерируется при первом запуске.

## Структура

```
cmd/server          точка входа (конфиг, БД, миграции, шедулер, сервер)
internal/config     конфигурация из переменных окружения
internal/models     структуры данных, валидация, JSON-теги
internal/security   bcrypt, JWT, PGP, HMAC, Луна
internal/repository SQL-запросы (параметризованные), транзакции
internal/service    бизнес-логика и интеграции (ЦБ РФ, SMTP)
internal/handler    HTTP-обработчики и ответы
internal/middleware JWT-аутентификация и логирование
internal/router     публичные и защищённые маршруты
migrations          SQL-схема (pgcrypto + 6 таблиц)
```

## Эндпоинты

Публичные: `GET /health`, `POST /register`, `POST /login`.

Защищённые (заголовок `Authorization: Bearer <token>`):

| Метод | Путь                             | Описание                  |
| ----- | -------------------------------- | ------------------------- |
| POST  | `/accounts`                      | создать счёт              |
| GET   | `/accounts`                      | список счетов             |
| POST  | `/accounts/{accountId}/deposit`  | пополнить                 |
| POST  | `/accounts/{accountId}/withdraw` | списать                   |
| GET   | `/accounts/{accountId}/predict`  | прогноз баланса (`?days=N`) |
| POST  | `/cards`                         | выпустить карту           |
| GET   | `/cards`                         | список карт               |
| POST  | `/cards/{cardId}/pay`            | оплата картой             |
| POST  | `/transfer`                      | перевод между счетами     |
| GET   | `/transactions`                  | история операций          |
| POST  | `/credits`                       | оформить кредит           |
| GET   | `/credits/{creditId}/schedule`   | график платежей           |
| GET   | `/analytics`                     | аналитика                 |
| GET   | `/cbr/rate`                      | ключевая ставка + маржа   |

## Переменные окружения

Все настройки задаются через переменные окружения (см. `.env.example`):
`JWT_SECRET`, `HMAC_SECRET` (секреты — поменяйте перед продакшеном), `SMTP_*`
(если пусто — письма пишутся в лог), `CBR_MARGIN`, `CBR_DEFAULT_RATE`,
`SCHEDULER_INTERVAL_HOURS` (по умолчанию 12), `OVERDUE_PENALTY_RATE` (0.10),
`MAX_FORECAST_DAYS` (365).

## Пример

```bash
# Регистрация
curl -s -X POST localhost:8080/register -H 'Content-Type: application/json' \
  -d '{"username":"alice","email":"alice@example.com","password":"password123"}'

# Вход и сохранение токена
TOKEN=$(curl -s -X POST localhost:8080/login -H 'Content-Type: application/json' \
  -d '{"email":"alice@example.com","password":"password123"}' | jq -r .token)

# Создать счёт и пополнить
curl -s -X POST localhost:8080/accounts -H "Authorization: Bearer $TOKEN"
curl -s -X POST localhost:8080/accounts/1/deposit -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' -d '{"amount": 1000}'
```

## Безопасность

Пароли и CVV — bcrypt; номер и срок карты — PGP, плюс HMAC-SHA256 для контроля
целостности; JWT подписывается `JWT_SECRET`. Каждая операция со счётом/картой/
кредитом проверяет принадлежность ресурса текущему пользователю. Поддерживается
только валюта RUB.
