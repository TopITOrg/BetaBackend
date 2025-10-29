-- +goose Up
-- +goose StatementBegin

create table attachment_types
(
    id         bigserial,
    name       varchar(128) not null,
    created_at timestamp    not null default now(),
    updated_at timestamp    not null default now(),
    is_deleted bool         not null default false
);

create unique index attachment_types_name_uk
    on attachment_types (name)
    where attachment_types.is_deleted = false;


create table tags
(
    id         bigserial,
    name       varchar(255) not null,
    created_at timestamp    not null default now(),
    updated_at timestamp    not null default now(),
    is_deleted bool         not null default false
);


create unique index tags_name_uk
    on tags (name)
    where tags.is_deleted = false;


create table posts
(
    id         bigserial,
    title      varchar(255) not null,
    content    text         not null,
    creator_id bigint       not null,
    created_at timestamp    not null default now(),
    updated_at timestamp    not null default now(),
    is_deleted bool         not null default false
);


create index posts_creator_id_idx
    on posts (creator_id)
    where posts.is_deleted = false;


create index posts_created_at_idx
    on posts (created_at)
    where posts.is_deleted = false;


create table attachments
(
    id         bigserial,
    filename   varchar(255) not null,
    type_id    bigint       not null,
    created_at timestamp    not null default now(),
    updated_at timestamp    not null default now(),
    is_deleted bool         not null default false
);


create table post_attachments
(
    post_id       bigint not null,
    attachment_id bigint not null,

    primary key (post_id, attachment_id)
);

create table post_tags
(
    post_id bigint not null,
    tag_id  bigint not null,

    primary key (post_id, tag_id)
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table post_tags;
drop table post_attachments;
drop table posts;
drop table attachments;
drop table tags;
drop table attachment_types;
-- +goose StatementEnd