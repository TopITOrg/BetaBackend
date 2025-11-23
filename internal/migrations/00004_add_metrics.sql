-- +goose Up
-- +goose StatementBegin
create table metrics (
    id           bigserial    primary key,
    name         varchar(255) not null,
    description  text         not null,
    units        varchar(32)  not null,
    club_id      bigint       not null,
    created_at   timestamp    not null default now(),
    updated_at   timestamp    not null default now(),
    is_deleted   boolean      not null default false,

    constraint fk_club foreign key (club_id) references clubs (id) on delete restrict
);

create table metrics_targets(
    id         bigserial            primary key,
    metric_id  bigint               not null,
    user_id    bigint               not null,
    value      double precision     not null,
    created_at timestamp            not null default now(),
    updated_at timestamp            not null default now(),
    is_deleted boolean              not null default false,

    constraint fk_metric foreign key (metric_id) references metrics (id) on delete restrict,
    constraint fk_user foreign key (user_id) references users (id) on delete restrict
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table metrics;
drop table metrics_targets;
-- +goose StatementEnd
