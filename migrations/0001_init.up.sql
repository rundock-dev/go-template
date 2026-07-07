-- 0001_init (up) — initial schema.
--
-- Creates the users table. The UNIQUE constraint on email implicitly creates a
-- supporting index, so no separate index on email is required.
--
-- updated_at: created_at and updated_at both default to now(). updated_at is
-- maintained by the application (the repository sets it on write), keeping time
-- handling explicit in Go rather than relying on a database trigger. If you would
-- rather the database enforce it, add a BEFORE UPDATE trigger in a later migration.

CREATE TABLE users (
    id         BIGSERIAL   PRIMARY KEY,
    email      TEXT        NOT NULL UNIQUE,
    name       TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
