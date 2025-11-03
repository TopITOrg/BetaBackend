-- +goose Up
-- +goose StatementBegin
create table education_levels (
                                  id                  bigserial    primary key,
                                  name                varchar(128) not null,
                                  created_at          timestamp    not null default now(),
                                  is_deleted          boolean      not null default false
);

create table sport_types (
                             id                  bigserial     primary key,
                             name                varchar(255)  not null,
                             created_at          timestamp     not null default now(),
                             updated_at          timestamp     not null default now(),
                             is_deleted          boolean       not null default false
);

create table clubs (
                       id                  bigserial    primary key,
                       name                varchar(255) not null,
                       description         text         not null,
                       sport_type_id       bigint       not null,
                       teacher_id          bigint       not null,
                       total_places        int,
                       place               text         not null,
                       education_level_id  bigint       not null,
                       required_workout_per_week int    not null,
                       created_at          timestamp    not null default now(),
                       updated_at          timestamp    not null default now(),
                       is_deleted          boolean      not null default false,
                       constraint fk_club_sport_type foreign key (sport_type_id) references sport_types (id) on delete restrict,
                       constraint fk_club_teacher foreign key (teacher_id) references users (id) on delete restrict,
                       constraint fk_club_edu_level foreign key (education_level_id) references education_levels (id) on delete restrict
);


create table reviews (
                         id         bigserial   primary key,
                         rating     int         not null,
                         content    text        not null,
                         creator_id bigint      not null,
                         club_id    bigint      not null,
                         created_at timestamp   not null default now(),
                         updated_at timestamp   not null default now(),
                         is_deleted boolean     not null default false,
                         constraint fk_review_creator foreign key (creator_id) references users (id) on delete restrict,
                         constraint fk_review_club foreign key (club_id) references clubs (id) on delete restrict
);

create unique index clubs_name_uk
    on clubs (name)
    where clubs.is_deleted = false;

create unique index education_levels_name_uk
    on education_levels (name)
    where education_levels.is_deleted = false;

create unique index sport_types_name_uk
    on sport_types (name)
    where sport_types.is_deleted = false;
create unique index reviews_creator_club_uk
    on reviews (creator_id, club_id)
    where (is_deleted = false);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table clubs;
drop table sport_types;
drop table education_levels;
drop table reviews;
-- +goose StatementEnd