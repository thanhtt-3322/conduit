CREATE TABLE users (
    id         bigserial PRIMARY KEY,
    created_at timestamptz,
    updated_at timestamptz,
    deleted_at timestamptz,
    username   text NOT NULL,
    email      text NOT NULL,
    password   text NOT NULL,
    bio        text,
    image      text
);
-- Tên index trùng với quy ước GORM để dễ đối chiếu với models.User.
CREATE UNIQUE INDEX idx_users_username ON users (username);
CREATE UNIQUE INDEX idx_users_email ON users (email);
CREATE INDEX idx_users_deleted_at ON users (deleted_at);
