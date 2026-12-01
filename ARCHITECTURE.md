# MedBooking

Сервис записи к специалистам (вариант 7). Клиент выбирает процедуру и врача,
записывается на свободное время, может отменить визит. У каждого специалиста
свой график работы, у каждой процедуры своя длительность.

## Роли и сценарии

Клиент:
- регистрация и вход;
- просмотр процедур и специалистов;
- запись на приём;
- перенос и отмена записи (не позже чем за 2 часа до начала);
- список своих записей.

Специалист:
- расписание на день;
- настройка графика работы по дням недели;
- отметка, что приём состоялся.

Администратор:
- справочник процедур (название, длительность, цена);
- добавление и отключение специалистов;
- какие процедуры оказывает специалист.

## Сущности

- `users` — пользователи всех ролей
- `specialists` — профиль специалиста
- `procedures` — процедуры
- `specialist_procedures` — какие процедуры делает специалист (N:M)
- `work_schedules` — график работы по дням недели
- `appointments` — записи на приём

## C4 Container

![C4 Container](docs/c4-container.png)

Исходник: [docs/c4-container.mmd](docs/c4-container.mmd)

Одно приложение Backend API на Go и PostgreSQL. Миграции применяет отдельный
контейнер перед стартом приложения. Двойную запись на одно время не даёт
транзакция с `SELECT ... FOR UPDATE` по специалисту.

## ER-диаграмма

![ERD](docs/erd.png)

Исходник: [docs/erd.mmd](docs/erd.mmd)

### users
| поле | тип | ограничения |
|---|---|---|
| id | uuid | PK |
| email | varchar(255) | NOT NULL, UNIQUE |
| password_hash | varchar(255) | NOT NULL |
| full_name | varchar(150) | NOT NULL |
| phone | varchar(20) | |
| role | varchar(20) | NOT NULL, CHECK (client, specialist, admin) |
| created_at | timestamptz | NOT NULL |

### specialists
| поле | тип | ограничения |
|---|---|---|
| id | uuid | PK |
| user_id | uuid | NOT NULL, UNIQUE, FK users ON DELETE CASCADE |
| specialization | varchar(100) | NOT NULL |
| bio | text | |
| is_active | boolean | NOT NULL, DEFAULT true |
| created_at | timestamptz | NOT NULL |

### procedures
| поле | тип | ограничения |
|---|---|---|
| id | uuid | PK |
| name | varchar(150) | NOT NULL, UNIQUE |
| description | text | |
| duration_min | int | NOT NULL, CHECK 15..480 |
| price | numeric(10,2) | NOT NULL, CHECK >= 0 |
| created_at | timestamptz | NOT NULL |

### specialist_procedures
| поле | тип | ограничения |
|---|---|---|
| specialist_id | uuid | PK, FK specialists ON DELETE CASCADE |
| procedure_id | uuid | PK, FK procedures ON DELETE CASCADE |

### work_schedules
| поле | тип | ограничения |
|---|---|---|
| id | uuid | PK |
| specialist_id | uuid | NOT NULL, FK specialists ON DELETE CASCADE |
| weekday | smallint | NOT NULL, CHECK 1..7 |
| start_time | time | NOT NULL |
| end_time | time | NOT NULL, CHECK end_time > start_time |

UNIQUE (specialist_id, weekday).

### appointments
| поле | тип | ограничения |
|---|---|---|
| id | uuid | PK |
| client_id | uuid | NOT NULL, FK users ON DELETE RESTRICT |
| specialist_id | uuid | NOT NULL, FK specialists ON DELETE RESTRICT |
| procedure_id | uuid | NOT NULL, FK procedures ON DELETE RESTRICT |
| start_at | timestamptz | NOT NULL |
| end_at | timestamptz | NOT NULL, CHECK end_at > start_at |
| status | varchar(20) | NOT NULL, CHECK (scheduled, completed, cancelled) |
| comment | text | |
| created_at | timestamptz | NOT NULL |
| updated_at | timestamptz | NOT NULL |

### Связи

- users 1:0..1 specialists
- specialists N:M procedures через specialist_procedures
- specialists 1:N work_schedules
- users / specialists / procedures 1:N appointments

Для записей стоит RESTRICT, чтобы нельзя было удалить врача или процедуру
вместе с историей приёмов. Профиль, график и связи специалиста удаляются
каскадом.

Индексы: `appointments (specialist_id, start_at)`, `appointments (client_id, start_at)`,
`appointments (procedure_id)`, `specialist_procedures (procedure_id)`.

## REST API

Полная спецификация: [openapi.yaml](openapi.yaml). Базовый путь `/api/v1`.

| метод | путь | описание | доступ | код |
|---|---|---|---|---|
| POST | /auth/register | регистрация клиента | все | 201 |
| POST | /auth/login | вход, получение токена | все | 200 |
| GET | /procedures | список процедур | авторизован | 200 |
| POST | /procedures | добавить процедуру | admin | 201 |
| GET | /procedures/{id} | процедура по id | авторизован | 200 |
| PUT | /procedures/{id} | изменить процедуру | admin | 200 |
| DELETE | /procedures/{id} | удалить процедуру | admin | 204 |
| GET | /specialists | список специалистов | авторизован | 200 |
| GET | /specialists/{id} | специалист по id | авторизован | 200 |
| GET | /appointments | расписание специалиста за период | specialist, admin | 200 |
| POST | /appointments | записаться на приём | client | 201 |
| GET | /appointments/{id} | запись по id | владелец, specialist, admin | 200 |
| POST | /appointments/{id}/cancel | отменить запись | владелец, admin | 200 |
