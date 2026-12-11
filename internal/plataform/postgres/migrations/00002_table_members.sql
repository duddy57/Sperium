-- +goose Up
CREATE TABLE members (
  id uuid PRIMARY KEY DEFAULT uuidV7(),
  tenant_id uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
  email varchar(255) NOT NULL,
  role varchar(100) NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  UNIQUE (tenant_id, email)
);

-- +goose Down
DROP TABLE members;
