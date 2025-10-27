-- +goose Up
-- +goose StatementBegin


create table if not exists event_types
(
    id         bigint generated always as identity primary key,
    name       varchar(255) not null,
    created_at timestamp    not null default now(),
    updated_at timestamp    not null default now(),
    is_deleted bool         not null default false
);


create unique index if not exists event_types_name_uk
    on event_types (name)
    where event_types.is_deleted = false;


create table if not exists sport_types
(
    id         bigint generated always as identity primary key,
    name       varchar(255) not null,
    created_at timestamp    not null default now(),
    updated_at timestamp    not null default now(),
    is_deleted bool         not null default false
);


create unique index if not exists sport_types_name_uk
    on sport_types (name)
    where sport_types.is_deleted = false;


create table if not exists events
(
    id               bigint generated always as identity primary key,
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
    is_deleted       bool         not null default false,

    constraint fk_event_sport_type foreign key (sport_type_id) references sport_types (id) on delete restrict,
    constraint fk_event_creator foreign key (creator_id) references users (id) on delete restrict,
    constraint fk_event_type foreign key (type_id) references event_types (id) on delete restrict,
    constraint events_dates_check check (end_date > start_date)
);

create table if not exists event_join_requests
(
    event_id   bigint       not null,
    user_id    bigint       not null,
    status     varchar(128) not null,
    created_at timestamp    not null default now(),
    updated_at timestamp    not null default now(),
    is_deleted bool         not null default false,

    primary key (event_id, user_id),

    constraint fk_event_join_request_event foreign key (event_id) references events (id) on delete cascade,
    constraint fk_event_join_request_user foreign key (user_id) references users (id) on delete cascade
);

create table if not exists achievements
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