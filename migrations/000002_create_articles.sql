-- +goose Up
CREATE TABLE articles(
    id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    author_id INT NOT NULL,
    title TEXT NOT NULL,
    body TEXT NOT NULL
);
-- +goose Down
DROP TABLE articles;