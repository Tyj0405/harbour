CREATE TABLE companies
(
    id                bigserial PRIMARY KEY,
    name              text         NOT NULL,
    registration_code text         NOT NULL,
    email             varchar(254) NOT NULL,
    phone_number      text         NOT NULL,
    created_at timestamptz NOT NULL DEFAULT current_timestamp,
    deleted_at timestamptz
);

CREATE TABLE company_addresses
(
    company_id bigint NOT NULL REFERENCES companies (id),
    address_id bigint NOT NULL REFERENCES addresses (id),
    PRIMARY KEY (company_id, address_id)
);

CREATE TABLE company_profile_images
(
    company_id bigint NOT NULL REFERENCES companies (id),
    file_id    bigint NOT NULL REFERENCES files (id),
    PRIMARY KEY (company_id, file_id)
);

-- name: ListShippingCompanyOptions :many
SELECT id, name
FROM companies
WHERE deleted_at IS NULL
ORDER BY name, id;

