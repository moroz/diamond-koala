-- +goose Up
-- +goose StatementBegin
alter database diamond_koala_dev set timezone to 'UTC';

create extension if not exists citext;

create table users (
  id uuid not null primary key default (uuidv7()),
  email citext not null unique,
  password_hash text,
  inserted_at timestamp not null default (now()),
  updated_at timestamp not null default (now())
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table users;
-- +goose StatementEnd
