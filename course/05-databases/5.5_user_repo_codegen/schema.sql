CREATE TABLE IF NOT EXISTS users (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    email VARCHAR(255) NOT NULL UNIQUE CHECK (length(trim(email)) > 0),
    name VARCHAR(255) NOT NULL CHECK (length(trim(name)) > 0),
    age INT NOT NULL CHECK (age >= 0 AND age <= 150),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);