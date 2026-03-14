-- +goose Up

create table if not exists contributions
(
    id         uuid primary key default uuidv7(),
    user_id    uuid not null,
    project_id uuid not null,
    amount     bigint not null,
    created_at timestamptz default now(),

    constraint contributions_amount_check check (amount > 0)
);

-- TODO: status required. "pending_deatils" when a bank account is not provided in user service
create table if not exists payouts
(
    id         uuid primary key default uuidv7(),
    project_id uuid not null,
    -- user_id is denormalized from the project service so that payouts can be filtered
    -- by owner without a cross-service call on every request. The value is taken from
    -- the project.finished Kafka event (event.Project.UserID) at payout creation time.
    user_id    uuid not null,
    created_at timestamptz default now()
);

-- tracks processed kafka events for consumer idempotency
create table if not exists processed_events (
    event_id   uuid        not null,
    created_at timestamptz not null default now(),

    constraint processed_events_pk primary key (event_id)
);

-- +goose Down

drop table if exists processed_events;
drop table if exists payouts;
drop table if exists contributions;
