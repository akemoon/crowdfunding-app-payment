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
    project_id uuid,
    -- user_id is denormalized from the project service so that payouts can be filtered
    -- by owner without a cross-service call on every request
    user_id    uuid not null,
    created_at timestamptz default now(),

    constraint payouts_pk primary key (project_id)
);

-- +goose Down

drop table if exists payouts;
drop table if exists contributions;
