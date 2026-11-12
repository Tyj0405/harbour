-- +goose Up
DROP TABLE username_passwords;
DROP TABLE email_passwords;

-- +goose Down
create table username_passwords
(
    id      bigserial
        primary key,
    user_id bigint not null
        unique
        references users
);

create table email_passwords
(
    id      bigserial
        primary key,
    user_id bigint not null
        unique
        references users
);

