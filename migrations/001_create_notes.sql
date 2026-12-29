-- +goose Up
-- IF NOT EXISTS: a database made before goose already has the table and must not fail on the first run.
CREATE TABLE IF NOT EXISTS notes(
    id uuid primary key,
    title TEXT,
    content TEXT,
    format TEXT
);

-- +goose Down
DROP TABLE notes;
