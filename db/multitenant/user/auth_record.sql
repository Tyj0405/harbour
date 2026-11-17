CREATE TABLE user_auth_records
(
    id bigserial PRIMARY KEY ,
    user_id bigint NOT NULL REFERENCES users(id),
    created_at timestamptz NOT NULL DEFAULT current_timestamp,
    ip_address VARCHAR(45) NOT NULL
);
