-- +goose Up
CREATE TABLE IF NOT EXISTS departments (
    id SERIAL PRIMARY KEY,
    name VARCHAR(200) NOT NULL,
    parent_id INTEGER REFERENCES departments(id) ON DELETE SET NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_departments_parent_id ON departments(parent_id);

CREATE UNIQUE INDEX idx_departments_name_parent 
    ON departments(name, parent_id) 
    WHERE parent_id IS NOT NULL;
CREATE UNIQUE INDEX idx_departments_name_root 
    ON departments(name) 
    WHERE parent_id IS NULL;

-- +goose Down
DROP TABLE IF EXISTS departments CASCADE;