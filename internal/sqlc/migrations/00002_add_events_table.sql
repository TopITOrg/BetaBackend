-- +goose Up
-- +goose StatementBegin


create table event_types
(
    id         bigserial primary key ,
    name       varchar(255) not null,
    created_at timestamp    not null default now(),
    updated_at timestamp    not null default now(),
    is_deleted bool         not null default false
);


create unique index event_types_name_uk
    on event_types (name)
    where event_types.is_deleted = false;


create table sport_types
(
    id         bigserial primary key ,
    name       varchar(255) not null,
    created_at timestamp    not null default now(),
    updated_at timestamp    not null default now(),
    is_deleted bool         not null default false
);


create unique index sport_types_name_uk
    on sport_types (name)
    where sport_types.is_deleted = false;


create table events
(
    id               bigserial primary key ,
    name             varchar(255) not null,
    description      text         not null,
    start_date       timestamp    not null,
    end_date         timestamp    not null,
    live_stream_link text,
    sport_type_id    bigint       not null,
    creator_id       bigint       not null,
    type_id          bigint       not null,
    total_places     integer,
    place            text         not null,
    created_at       timestamp    not null default now(),
    updated_at       timestamp    not null default now(),
    is_deleted       bool         not null default false
);

create table event_join_requests
(
    event_id   bigint       not null,
    user_id    bigint       not null,
    status     varchar(128) not null,
    created_at timestamp    not null default now(),
    updated_at timestamp    not null default now(),
    is_deleted bool         not null default false,

    primary key (event_id, user_id)
);

create table achievements
(
    user_id    bigint    not null,
    event_id   bigint    not null,
    place      integer   not null,
    created_at timestamp not null default now(),
    updated_at timestamp not null default now(),
    is_deleted bool      not null default false,

    primary key (event_id, user_id, place)
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table achievements;
drop table event_join_requests;
drop table events;
drop table sport_types;
drop table event_types;
-- +goose StatementEnd