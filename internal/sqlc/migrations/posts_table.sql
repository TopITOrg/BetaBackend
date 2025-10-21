-- +goose Up
-- +goose StatementBegin

create table if not exists attachment_types
(
    id         bigint generated always as identity primary key,
    name       varchar(128) not null,
    created_at timestamptz  not null default now(),
    updated_at timestamptz  not null default now(),
    is_deleted bool         not null default false
    );

create unique index if not exists attachment_types_name_uk
    on attachment_types (name)
    where attachment_types.is_deleted = false;


create table if not exists tags
(
    id         bigint generated always as identity primary key,
    name       varchar(255) not null,
    created_at timestamptz  not null default now(),
    updated_at timestamptz  not null default now(),
    is_deleted bool         not null default false
    );


create unique index if not exists tags_name_uk
    on tags (name)
    where tags.is_deleted = false;


create table if not exists posts
(
    id          bigint generated always as identity primary key,
    title       varchar(255) not null,
    content     text         not null,
    creator_id  bigint       not null,
    created_at  timestamptz  not null default now(),
    updated_at  timestamptz  not null default now(),
    is_deleted  bool         not null default false,

    constraint fk_post_creator foreign key (creator_id) references users (id) on delete restrict
    );


create index if not exists posts_creator_id_idx
    on posts (creator_id)
    where posts.is_deleted = false;


create index if not exists posts_created_at_idx
    on posts (created_at)
    where posts.is_deleted = false;


create table if not exists attachments
(
    id         bigint generated always as identity primary key,
    filename   varchar(255) not null,
    type_id    bigint       not null,
    created_at timestamptz  not null default now(),
    updated_at timestamptz  not null default now(),
    is_deleted bool         not null default false,

    constraint fk_attachment_type foreign key (type_id) references attachment_types (id) on delete restrict
    );


create index if not exists attachments_type_id_idx
    on attachments (type_id)
    where attachments.is_deleted = false;


create table if not exists post_attachments
(
    post_id       bigint not null,
    attachment_id bigint not null,

    primary key (post_id, attachment_id),

    constraint fk_post_attachment_post foreign key (post_id) references posts (id) on delete cascade,
    constraint fk_post_attachment_attachment foreign key (attachment_id) references attachments (id) on delete cascade
    );


create index if not exists post_attachments_post_id_idx
    on post_attachments (post_id);


create index if not exists post_attachments_attachment_id_idx
    on post_attachments (attachment_id);


create table if not exists post_tags
(
    post_id bigint not null,
    tag_id  bigint not null,

    primary key (post_id, tag_id),

    constraint fk_post_tag_post foreign key (post_id) references posts (id) on delete cascade,
    constraint fk_post_tag_tag foreign key (tag_id) references tags (id) on delete cascade
    );


create index if not exists post_tags_post_id_idx
    on post_tags (post_id);


create index if not exists post_tags_tag_id_idx
    on post_tags (tag_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table if exists post_tags;
drop table if exists post_attachments;
drop table if exists posts;
drop table if exists attachments;
drop table if exists tags;
drop table if exists attachment_types;
-- +goose StatementEnd