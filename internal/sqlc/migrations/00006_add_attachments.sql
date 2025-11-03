-- +goose Up
-- +goose StatementBegin
create table attachment_types (
                                  id         bigserial    primary key,
                                  name       varchar(128) unique not null,
                                  created_at timestamp    not null default now(),
                                  is_deleted boolean      not null default false
);

create unique index attachment_types_name_uk
    on attachment_types (name)
    where attachment_types.is_deleted = false;

create table attachments (
                             id         bigserial    primary key,
                             filename   varchar(255) not null,
                             type_id    bigint       not null,
                             created_at timestamp    not null default now(),
                             updated_at timestamp    not null default now(),
                             is_deleted boolean      not null default false,

                             constraint fk_attachment_type foreign key (type_id) references attachment_types (id) on delete restrict
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table attachments;
drop table attachment_types;
-- +goose StatementEnd