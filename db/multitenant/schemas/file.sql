CREATE TABLE files
(
    id          bigserial PRIMARY KEY,
    filename    text    NOT NULL,
    url         text    NOT NULL,
    size_kb     integer NOT NULL,
    mimetype    text    NOT NULL,
    uploader_id bigint  NOT NULL REFERENCES users (id)
);