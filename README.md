<div align="center">

# SportIsle
## Система бронирования спортивных площадок (серверная часть)


[![Go Version](https://img.shields.io/badge/Go-1.25+-00ADD8?style=flat&logo=go)](https://golang.org/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-4169E1?style=flat&logo=postgresql&logoColor=white)](https://www.postgresql.org/)
[![Redis](https://img.shields.io/badge/Redis-7-FF4438?style=flat&logo=redis&logoColor=white)](https://redis.io/)
[![Yandex Object Storage](https://img.shields.io/badge/Yandex_Object_Storage-S3-FFCC00?style=flat&logo=yandex&logoColor=black)](https://cloud.yandex.ru/services/storage)
[![Yandex 360](https://img.shields.io/badge/Yandex_360-Mail-FFCC00?style=flat&logo=yandex&logoColor=black)](https://360.yandex.ru/)

[Функции](#функции) • [Стэк технологий](#стэк-технологий) • [Структура проекта](#структура-проекта) • [Воркеры](#фоновые-планировщики) • [API](#endpoints-58)


![](./banner.png)

</div>

---

## Описание

**Cистема бронирования спортивных площадок**, написанна на Go с использованием чистой архитектуры. Система обеспечивает полный цикл управления площадками: от регистрации и верификации владельцев до бронирования слотов, отзывов и уведомлений.

Поддерживаются три роли: клиент, владелец площадки и администратор.


## Функции

### Бронирование
- **Слоты времени** — генерация расписания по шаблонам с учётом часового пояса площадки
- **Распределённые блокировки** -  Redis-lock на слоты для предотвращения двойного бронирования
- **Лимиты** - не более 2 активных бронирований на пользователя
- **Защита от отмен** - блокировка на 14 дней при 2+ отменах за неделю

### Пользователи и безопасность
- **JWT-аутентификация** - управления сессиями
- **Google OAuth 2.0** - вход через Google аккаунт
- **Email-верификация** - код подтверждения при регистрации и сбросе пароля
- **Agron2** - хэширование паролей с помощью Argon2

### Площадки
- **Управление площадками** -  создание, обновление, модерация администратором
- **Геолокация** - определение часового пояса по координатам (tzf)
- **Яндекс карты** - интеграция для геокодирования адресов
- **Рейтинги** - отзывы с разбивкой по инфраструктуре, персоналу и покрытию

### Инфраструктура
- **Yandex Object Storage** - хранение фото и видео
- **Yandex 360** - письма о бронированиях, отменах, подтверждениях
- **Фоновые воркеры** -  автоматическое завершение бронирований, генерация слотов, проверка нарушений
- **Docker** - полная контейнеризация с Docker Compose

## Стэк технологий

| Категория | Технология |
|----------|------------|
| Язык | Go 1.25+ |
| Роутер | Gorilla Mux |
| База данных | PostgreSQL 16 |
| Кэш | Redis 7 |
| Миграции | Goose v3 |
| Аунтентификация | JWT |
| Хэширование паролей | Argon2 |
| OAuth | Google OAuth 2.0 |
| Хранилище файлов | Yandex Object Storage |
| Email | Yandex 360 |
| Геолокация | tzf |
| Карты | Yandex Maps API |
| Логирование | Logrus |

## Структура проекта

```
backend/
├── cmd/
│   └── main.go
├── internal/
│   ├── app/
│   │   └── app.go
│   ├── config/
│   │   └── config.go
│   ├── domain/
│   │   ├── application.go
│   │   ├── booking.go
│   │   ├── errors.go
│   │   ├── favorite.go
│   │   ├── file.go
│   │   └── review.go
│   │   ├── session.go
│   │   └── timeSlot.go
│   │   ├── user.go
│   │   └── venue.go
│   ├── repository/
│   │   ├── repository.go
│   │   ├── bookings.go
│   │   ├── users.go
│   │   ├── venues.go
│   │   ├── timeSlots.go
│   │   ├── reviews.go
│   │   ├── favorites.go
│   │   ├── sessions.go
│   │   ├── files.go
│   │   └── applications.go
│   ├── service/
│   │   ├── service.go
│   │   ├── auths.go
│   │   ├── bookings.go
│   │   ├── users.go
│   │   ├── venues.go
│   │   ├── timeSlots.go
│   │   ├── reviews.go
│   │   ├── favorites.go
│   │   ├── files.go
│   │   ├── admins.go
│   │   └── emails.go
│   ├── transport/
│   │   └── rest/v1/
│   │       ├── handler.go
│   │       ├── auth.go
│   │       ├── booking.go
│   │       ├── venues.go
│   │       ├── timeslot.go
│   │       ├── reviews.go
│   │       ├── favorites.go
│   │       ├── user.go
│   │       └── admins.go
│   ├── middleware/
│   ├── server/
│   └── workers/
│       └── workers.go
├── pkg/
│   ├── auth/
│   ├── cache/
│   ├── database/
│   │   └── migrations/
│   ├── email/
│   ├── hash/
│   ├── logger/
│   ├── maps/
│   ├── oauth/
│   └── storage/
├── templates/
├── Dockerfile
└── go.mod
```

## Фоновые планировщики

| Воркер | Интервал |
|--------|----------|
| Изменить статус прошедшего свободного слота на статус 'past' | 30 мин |
| Изменить статус 'confirmed' после срока бронирования на статус 'completed'| 30 мин |
| Генерация новых слотов по шаблонам | 24 ч |
| Удаление старых незабронированных слотов | 24 ч |
| Проверка пропущенных визитов | 24 ч |
| Проверка на количество отмен бронирований | 24 ч |


## Endpoints (58)

### Аунтентификация (13)

| Метод | Endpoint | Описание |
|-------|----------|----------|
| POST | /api/v1/auths/registeration | Регистрация клиента |
| POST | /api/v1/auths/login | Вход по email/паролю |
| POST | /api/v1/auths/application | Заявка на регистрацию владельца |
| POST | /api/v1/auths/registeration-code | Отправить код верификации на email |
| GET | /api/v1/auths/oauth/google | Google OAuth URL |
| GET | /api/v1/auths/oauth/google/callback | Google OAuth callback |
| POST | /api/v1/auths/refresh | Обновление токенов |
| POST | /api/v1/auths/password-recovery | Восстановление пароля |
| POST | /api/v1/auths/password-reset | Сброс пароля |
| GET | /api/v1/auths/sessions | Получить все сессии |
| DELETE | /api/v1/auths/sessions/{session_id} | Завершить сессию |
| POST | /api/v1/auths/logout | Получить все сессии |

### Бронирования (9)

| Метод | Endpoint | Описание |
|-------|----------|----------|
| GET | /api/v1/bookings | Получить историю бронирований |
| GET | /api/v1/bookings/activity | Получить количество своих бронирований за неделю/за месяц | 
| GET | /api/v1/bookings/{owner_id} | Получить список бронирований по владельцу |
| GET | /api/v1/bookings/details/{booking_id} | Получить детали бронирования |
| POST | /api/v1/bookings/{venue_id} | Создать бронирование | 
| GET | /api/v1/bookings/{owner_id} | Получить список бронирований по владельцу |
| GET | /api/v1/bookings/{booking_id} | Подтвердить бронирование |
| GET | /api/v1/bookings/{booking_id}/cancelation | Отмена бронирования пользователем | 
| GET | /api/v1/bookings/{booking_id}/cancelation/owner | Отмена бронирования владельцем |


### Площадки (11)

| Метод | Endpoint | Описание |
|-------|----------|----------|
| GET | /api/v1/venues/filters | Получить список площадок с фильтрацией |
| GET | /api/v1/venues/details/{venue_id} | Получить детальную информацию о площадке |
| GET | /api/v1/venues/cities | Получить список городов активных площадок |
| GET | /api/v1/venues/mine | Получить список своих площадок |
| GET | /api/v1/venues/{venue_id}/statistics | Получить статистику о площадке |
| POST | /api/v1/venues | Создать площадку |
| PATCH | /api/v1/venues/{id} | Обновить информацию о площадке |
| DELETE | /api/v1/venues/{id} | Удалить площадку |
| PATCH | /api/v1/venues/{venue_id}/status | Сделать площадку неактивной/активной |
| PATCH | /api/v1/venues/{venue_id}/images | Загрузить фотографии |
| DELETE | /api/v1/venues/{venue_id}/images  | Удалить фотографии |

### Расписание (3)

| Метод | Endpoint | Описание |
|-------|----------|----------|
| GET | /api/v1/schedule | Посмотреть расписание площадки |
| GET | /api/v1/schedule/templates/{venue_id} | Посмотреть шаблоны расписания площадки |
| POST | /api/v1/schedule/{venue_id} | Создать расписание |


### Избранное (3)

| Метод | Endpoint | Описание |
|-------|----------|----------|
| GET | /api/v1/favorites | Получить списк избранных площадок |
| POST | /api/v1/favorites/{venue_id} | Добавить в избраное |
| DELETE | /api/v1/favorites/{favorite_id} | Удалить площдку из избранного |

### Отзывы (6)

| Метод | Endpoint | Описание |
|-------|----------|----------|
| GET | /api/v1/reviews | Получить список отзывов |
| POST | /api/v1/reviews/{booking_id} | Оставить отзыв о площадке после посещения |
| PATCH | /api/v1/reviews/{id}/owner | Ответить на отзыв владельцем |
| PATCH | /api/v1/reviews/{id}/admin | Ответить на отзыв администратором |
| DELETE | /api/v1/reviews/{id}/owner  | Удалить отзыв владельцем |
| DELETE | /api/v1/reviews/{id}/admin | Удалить отзыв администратором |

### Администрирование (8)

| Метод | Endpoint | Описание |
|-------|----------|----------|
| GET | /api/v1/admin/statistics | Общая статистика платформы |
| GET | /api/v1/admin/applications | Получить список заявок |
| GET | /api/v1/admin/application/cities | Получить список городов заявок |
| POST | /api/v1/admin/applications/{id}/approval | Одобрить заявку |
| POST | /api/v1/admin/applications/{id}/rejection | Отклонить заявку |
| GET | /api/v1/admin/venues | Получить список всех площадок на платформе |
| POST | /api/v1/admin/venues/{id}/approval | Одобрить размещение площадки на платформе|
| POST | /api/v1/admin/venues/{id}/rejection | Отклонить размещение площадки на платформе |

### Пользователи (5)

| Метод | Endpoint | Описание |
|-------|----------|----------|
| GET | /api/v1/users/profile | Посмотреть профиль |
| PATCH | /api/v1/users/profile | Обновить профиль |
| POST | /api/v1/users/photo | Загрузить аватарку |
| DELETE | /api/v1/users/photo | Удалить аватарку |
| POST | /api/v1/users/password | Сменить пароль |