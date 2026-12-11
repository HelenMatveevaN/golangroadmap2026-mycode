# Практика миграций БД (Библиотека книг)

Инструмент: `goose`  
СУБД: PostgreSQL (контейнер `postgres-sakila`, база `library`)

## Подготовка окружения (выполнено единожды)
```bash
# Создание базы данных
docker exec -it postgres-sakila psql -U sakila -d postgres -c "CREATE DATABASE library;"
```

## Основные команды (через Makefile)
* `make up` — применить миграции
* `make down` — откатить последнюю миграцию
* `make status` — проверить статус
* `make create name=<название>` — создать файл новой миграции

## История миграций
1. `create_authors_table` — создана таблица `authors` (id, name, birth_date, created_at, updated_at).
2. `create_books_table` — создана таблица `books` (id, title, author_id с внешним ключом на `authors`, published_year, created_at, updated_at) и индекс `idx_books_author_id`.
3. `create_readers_table` — создана таблица `readers` (id, full_name, email, created_at, updated_at) и уникальный регистронезависимый индекс `idx_readers_email_unique`.
