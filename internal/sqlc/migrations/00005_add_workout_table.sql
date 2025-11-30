-- +goose Up
-- +goose StatementBegin

create table workouts 
(
    id              bigserial primary key,
    club_id         bigint not null, 
    start_date      timestamp not null ,
    end_date        timestamp not null ,
    cancelled       bool not null default false,

    created_at      timestamp not null default now(),
    updated_at      timestamp not null default now(),
    is_deleted      boolean not null default false,

    constraint fk_workout_club foreign key (club_id) references clubs (id) on delete restrict

);




create table workout_attendees
(
    id              bigserial primary key ,
    workout_id      bigint not null,
    request_id      bigint not null,
    visited         boolean not null default false,
    review          text,

    created_at      timestamp not null default now(),
    updated_at      timestamp not null default now(),
    is_deleted      boolean not null default false,

    constraint fk_workout_attendee_workout foreign key (workout_id) references workouts (id) on delete restrict,
    constraint fk_workout_attendee_request foreign key (request_id) references club_join_requests (id) on delete restrict
);

create unique index workout_attendees_workout_request_uk
    on workout_attendees (workout_id, request_id)
    where workout_attendees.is_deleted = false;

create table workout_metrics 
(
  workout_attendee_id       bigint not null,
  metric_id                 bigint not null,
  value                     double precision not null,
  
  created_at                timestamp not null default now(),
  updated_at                timestamp not null default now(),
  is_deleted                boolean not null default false,


  primary key (workout_attendee_id, metric_id),
  constraint fk_workout_metric_attendee foreign key (workout_attendee_id) references workout_attendees (id) on delete restrict,
  constraint fk_workout_metric_metric foreign key (metric_id) references metrics (id) on delete restrict
);
-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin
drop table workout_metrics;
drop table workout_attendees;
drop table workouts;
-- +goose StatementEnd


