CREATE TABLE onloading_labels
(
    shipping_label_id bigint      NOT NULL REFERENCES shipping_labels (id) PRIMARY KEY,
    vessel_id         bigint      NOT NULL REFERENCES vessels (id),
    remarks           text,
    created_at        timestamptz NOT NULL DEFAULT current_timestamp,
    deleted_at        timestamptz
);

CREATE TABLE onloading_list_items
(
    id                 bigserial PRIMARY KEY,
    onloading_label_id bigint NOT NULL REFERENCES onloading_labels (shipping_label_id),
    cargo_id           bigint NOT NULL REFERENCES cargos (id),
    remarks            text,
    UNIQUE (onloading_label_id, cargo_id)
);

CREATE TABLE onloading_list_item_images
(
    onloading_list_item_id bigint NOT NULL REFERENCES onloading_list_items (id),
    file_id                bigint NOT NULL REFERENCES files (id),
    remarks                text,
    PRIMARY KEY (onloading_list_item_id, file_id)
);