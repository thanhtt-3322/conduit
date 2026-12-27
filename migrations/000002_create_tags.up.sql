CREATE TABLE tags (
    id   bigserial PRIMARY KEY,
    name text NOT NULL
);
CREATE UNIQUE INDEX idx_tags_name ON tags (name);
