-- +goose Up
-- +goose StatementBegin
ALTER TABLE books
    ADD COLUMN IF NOT EXISTS isbn VARCHAR(20) CHECK (isbn IS NULL OR length(trim(isbn)) > 0);

CREATE UNIQUE INDEX IF NOT EXISTS idx_books_isbn_unique ON books(isbn) WHERE isbn IS NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_books_isbn_unique;

ALTER TABLE books
    DROP COLUMN IF EXISTS isbn;
-- +goose StatementEnd
