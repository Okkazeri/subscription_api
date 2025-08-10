# API для управления подписками (CRUD)
Это RESTful API, написанное на Go для управления записями о подписках, использующее библиотеку `sqlx` для взаимодействия с базой данных и развертываемое через Docker Compose. Приложение поддерживает операции CRUD и рассчитывает общую стоимость подписок на основе ID пользователя и заданного диапазона дат.

## Содержание
* Функционал
* Требования
* Установка
* Настройка
* Запуск приложения
* Эндпоинты API

## Функционал
* Создание, чтение, обновление и удаление записей о подписках.
* Расчет общей стоимости подписок для пользователя за указанный диапазон дат с учетом дат начала и окончания подписок.
* Поддержка фильтрации подписок по ID пользователя и названию сервиса.
* Развертывание через Docker с интеграцией PostgreSQL.
* Настройка через переменные окружения для гибкости.
  
## Требования
* Docker и Docker Compose (рекомендуется последняя стабильная версия).
* Go 1.23 (для локальной разработки, если необходимо).
* Клиент PostgreSQL (опционально, для ручного взаимодействия с базой данных).

## Установка 

1. Склонируйте репозиторий:
```bash
git clone https://github.com/Okkazeri/subscriptions-api.git
cd subscriptions-api
```
2. Убедитесь, что Docker и Docker Compose установлены и работают на вашей системе.

## Настройка

Приложение использует переменные окружения, хранящиеся в файлах `.env` и `.conf.env.`:

### Пример `.env`

```plain
PG_NAME=your_name
PG_USER=yout_user
PG_PASSWORD=your_password
PG_HOST=your_host
PG_PORT=5432
```

### Пример `.conf.env`

```plain
ENV=local
```
* Параметр ENV лучше просто ставить `ENV=local`, при желании можно добавить сценарий `ENV=prod` и его отдельно обрабатывать.

## Запуск приложения
1. Сборка и запуск приложения с помощью Docker Compose:
   ```bash
   docker-compose up --build
   ```
   * Это соберет Go-приложение с использованием предоставленного Dockerfile и запустит сервис PostgreSQL.
2. API будет доступно по адресу http://localhost:8080/swagger/index.html

## Конечные точки API
* `POST /subscriptions` - Создание новой подписки.
  
  Пример тела запроса:
```json
{
    "service_name": "Yandex Plus",
    "price": 400,
    "user_id": "a60e05c4-a178-4416-86f6-d51de16c4c1f",
    "start_date": "07-2025"
}
```

* `GET /subscriptions` - Список всех подписок.

  Пример ответа:
```json
[
    {
        "id": "de0eceef-9ac1-4fd9-a40e-3da156ee8105",
        "service_name": "Yandex Plus",
        "price": 400,
        "user_id": "a60e05c4-a178-4416-86f6-d51de16c4c1f",
        "start_date": "07-2025"
    }
]
```
* `GET /subscriptions/{id}` - Получение подписки по ID.
  
   Пример URL:
```bash
http://localhost:8080/subscriptions/de0eceef-9ac1-4fd9-a40e-3da156ee8105
```
* `PUT /subscriptions/{id}` - Обновление подписки.

   Пример URL:
```bash
http://localhost:8080/subscriptions/de0eceef-9ac1-4fd9-a40e-3da156ee8105
```

Пример тела запроса:

```json
{
    "price": 1000,
    "end_date": "09-2025"
}
```
* `DELETE /subscriptions/{id}` - Удаление подписки.
* `GET /subscriptions/total` - Расчет общей стоимости подписок (параметры запроса: user_id, start_date, end_date).

   Пример URL:
```bash
http://localhost:8080/subscriptions/total?user_id=a60e05c4-a178-4416-86f6-d51de16c4c1f&start_date=07-2025&end_date=10-2025
```