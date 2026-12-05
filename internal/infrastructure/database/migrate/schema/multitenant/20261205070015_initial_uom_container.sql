-- +goose Up
insert into unit_of_measures (abbreviation, description)
values ('FCL', 'Full Container Load'),
       ('LCL', 'Less than Container Load'),
       ('Break Bulk', 'Break Bulk');

insert into container_standardized_sizes (width_ft, length_ft, height_ft)
VALUES (8, 20, 8),
       (8, 40, 8),
       (8, 40, 9),
       (8, 45, 9);

-- +goose Down
