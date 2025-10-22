-- +goose Up
-- +goose StatementBegin

-- создание таблицы event_types
create table if not exists event_types
(
    id         bigint generated always as identity primary key,
    name       varchar(255) not null,
    created_at timestamp  not null default now(),
    updated_at timestamp  not null default now(),
    is_deleted bool         not null default false
    );

-- уникальный индекс для названия типа события
create unique index if not exists event_types_name_uk
    on event_types (name)
    where event_types.is_deleted = false;

-- создание таблицы sport_types
create table if not exists sport_types
(
    id         bigint generated always as identity primary key,
    name       varchar(255) not null,
    created_at timestamp  not null default now(),
    updated_at timestamp  not null default now(),
    is_deleted bool         not null default false
    );

-- уникальный индекс для названия спортивного типа
create unique index if not exists sport_types_name_uk
    on sport_types (name)
    where sport_types.is_deleted = false;

-- создание таблицы events
create table if not exists events
(
    id                bigint generated always as identity primary key,
    name              varchar(255) not null,
    description       text         not null,
    start_date        timestamp  not null,
    end_date          timestamp  not null,
    live_stream_link  text,
    sport_type_id     bigint       not null,
    creator_id        bigint       not null,
    type_id           bigint       not null,
    total_places      integer,
    place             text         not null,
    created_at        timestamp  not null default now(),
    updated_at        timestamp  not null default now(),
    is_deleted        bool         not null default false,

    constraint fk_event_sport_type foreign key (sport_type_id) references sport_types (id) on delete restrict,
    constraint fk_event_creator foreign key (creator_id) references users (id) on delete restrict,
    constraint fk_event_type foreign key (type_id) references event_types (id) on delete restrict,
    constraint events_dates_check check (end_date > start_date)
    );

-- индекс для поиска событий по дате начала
create index if not exists events_start_date_idx
    on events (start_date)
    where events.is_deleted = false;

-- индекс для поиска событий по спортивному типу
create index if not exists events_sport_type_id_idx
    on events (sport_type_id)
    where events.is_deleted = false;

-- индекс для поиска событий по типу события
create index if not exists events_type_id_idx
    on events (type_id)
    where events.is_deleted = false;

-- индекс для поиска событий по создателю
create index if not exists events_creator_id_idx
    on events (creator_id)
    where events.is_deleted = false;

-- создание таблицы заявок на участие в событиях
create table if not exists event_join_requests
(
    event_id    bigint       not null,
    user_id     bigint       not null,
    status      varchar(128) not null,
    created_at  timestamp  not null default now(),
    updated_at  timestamp  not null default now(),
    is_deleted  bool         not null default false,

    primary key (event_id, user_id),

    constraint fk_event_join_request_event foreign key (event_id) references events (id) on delete cascade,
    constraint fk_event_join_request_user foreign key (user_id) references users (id) on delete cascade
    );

-- индекс для поиска заявок по пользователю
create index if not exists event_join_requests_user_id_idx
    on event_join_requests (user_id)
    where event_join_requests.is_deleted = false;

-- индекс для поиска заявок по статусу
create index if not exists event_join_requests_status_idx
    on event_join_requests (status)
    where event_join_requests.is_deleted = false;

-- создание таблицы достижений
create table if not exists achievements
(
    user_id     bigint      not null,
    event_id    bigint      not null,
    place       integer     not null,
    created_at  timestamp not null default now(),
    updated_at  timestamp not null default now(),
    is_deleted  bool        not null default false,

    primary key (event_id, user_id, place),

    constraint fk_achievement_user foreign key (user_id) references users (id) on delete cascade,
    constraint fk_achievement_event foreign key (event_id) references events (id) on delete cascade,
    constraint achievements_place_positive check (place > 0)
    );

-- индекс для поиска достижений по пользователю
create index if not exists achievements_user_id_idx
    on achievements (user_id)
    where achievements.is_deleted = false;

-- индекс для поиска достижений по месту
create index if not exists achievements_place_idx
    on achievements (place)
    where achievements.is_deleted = false;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- удаление таблиц в правильном порядке (сначала зависимые, потом основные)
drop table if exists achievements;
drop table if exists event_join_requests;
drop table if exists events;
drop table if exists sport_types;
drop table if exists event_types;
-- +goose StatementEnd