-- +goose Up
CREATE TABLE organizations (
  id uuid PRIMARY KEY,
  name varchar(100) NOT NULL,
  slug varchar(150) NOT NULL UNIQUE,
  created_at timestamptz NOT NULL
);

-- +goose Down
DROP TABLE organizations;
