CREATE TABLE shipping_labels
(
    id                  bigserial PRIMARY KEY,
    port_id             bigint      NOT NULL REFERENCES ports (id),
    company_id          bigint      NOT NULL REFERENCES companies (id),
    shipping_company_id bigint      NOT NULL REFERENCES companies (id),
    remarks             text,
    created_at          timestamptz NOT NULL DEFAULT current_timestamp,
    deleted_at          timestamptz
);

CREATE TABLE shipping_routes
(
    shipping_label_id bigint  NOT NULL REFERENCES shipping_labels (id),
    order_no          integer NOT NULL,
    address_id        bigint  NOT NULL REFERENCES addresses (id),
    callsign          text,
    PRIMARY KEY (shipping_label_id, order_no)
);

CREATE TABLE shipping_list_items
(
    id                bigserial PRIMARY KEY,
    shipping_label_id bigint NOT NULL REFERENCES shipping_labels (id),
    cargo_id          bigint NOT NULL REFERENCES cargos (id),
    remarks           text,
    UNIQUE (shipping_label_id, cargo_id)
);

CREATE TABLE shipping_list_item_images
(
    shipping_list_item_id bigint NOT NULL REFERENCES shipping_list_items (id),
    file_id               bigint NOT NULL REFERENCES files (id),
    remarks               text,
    PRIMARY KEY (shipping_list_item_id, file_id)
);

