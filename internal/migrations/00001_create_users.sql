-- +goose Up
CREATE TABLE users (
    id            uuid        PRIMARY KEY DEFAULT uuidv7(),
    first_name    text        NOT NULL,
    last_name     text        NOT NULL,
    email         text        NOT NULL,
    password_hash text        NOT NULL,
    date_of_birth date        NOT NULL,
    sex           text        NOT NULL CHECK (sex IN ('male', 'female', 'other', 'prefer_not_to_say')),
    last_login_at timestamptz,
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now()
);

-- Case-insensitive uniqueness: "A@x.com" and "a@x.com" are the same account,
-- enforced by the database even if two registrations race.
CREATE UNIQUE INDEX users_email_key ON users (lower(email));

-- There is deliberately no Down section: rolling back would drop the users table and its data.
