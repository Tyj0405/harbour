-- +goose Up
create sequence shipping_list_items_id_seq;
alter table shipping_list_items
    alter column id set default nextval('shipping_list_items_id_seq'::regclass);
alter sequence shipping_list_items_id_seq owned by shipping_list_items.id;

-- +goose Down
