-- +goose Up
ALTER TABLE users ADD COLUMN jwt_version integer NOT NULL DEFAULT 0;
ALTER TABLE users ADD COLUMN display_name varchar(50);
ALTER TABLE users ADD CONSTRAINT users_username_key UNIQUE (username);

-- +goose Down
ALTER TABLE users DROP COLUMN jwt_version;
ALTER TABLE users DROP COLUMN display_name;
ALTER TABLE users DROP CONSTRAINT users_username_key;