DB_DSN = "postgres://sakila:sakila@127.0.0.1:5432/library_v2?sslmode=disable"
MIGRATIONS_DIR = migrations

# Применить все новые миграции
up:
	goose -dir $(MIGRATIONS_DIR) postgres $(DB_DSN) up

# Откатить последнюю миграцию
down:
	goose -dir $(MIGRATIONS_DIR) postgres $(DB_DSN) down

# Показать текущий статус всех миграций
status:
	goose -dir $(MIGRATIONS_DIR) postgres $(DB_DSN) status

# Создать новую SQL-миграцию (использование: make create name=create_books_table)
create:
	goose -dir $(MIGRATIONS_DIR) create $(name) sql

# Проверить таблицы в БД через Docker
db-tables:
	docker exec -it postgres-sakila psql -U sakila -d library_v2 -c "\dt"
