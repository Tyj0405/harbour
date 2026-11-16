CREATE TABLE unloading_labels
(
    shipping_label_id bigint      NOT NULL REFERENCES shipping_labels (id) PRIMARY KEY,
    vessel_id         bigint      NOT NULL REFERENCES vessels (id),
    remarks           text,
    created_at        timestamptz NOT NULL DEFAULT current_timestamp,
    deleted_at        timestamptz
);

CREATE TABLE unloading_list_items
(
    id                 bigserial PRIMARY KEY,
    unloading_label_id bigint NOT NULL REFERENCES unloading_labels (shipping_label_id),
    cargo_id           bigint NOT NULL REFERENCES cargos (id),
    remarks            text,
    UNIQUE (unloading_label_id, cargo_id)
);

CREATE TABLE unloading_list_item_images
(
    unloading_list_item_id bigint NOT NULL REFERENCES unloading_list_items (id),
    file_id                bigint NOT NULL REFERENCES files (id),
    remarks                text,
    PRIMARY KEY (unloading_list_item_id, file_id)
);

