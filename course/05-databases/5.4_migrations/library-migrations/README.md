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
