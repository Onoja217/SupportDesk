-- +goose Up
-- Baseline migration: reserves the migration sequence before application tables
-- are introduced in separately reviewed feature work.
SELECT 1;

-- +goose Down
-- Intentionally empty: this baseline creates no application objects.
SELECT 1;
