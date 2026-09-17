CREATE TABLE restaurants (
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name         TEXT NOT NULL,
    neighborhood TEXT NOT NULL DEFAULT '',
    cuisine      TEXT NOT NULL DEFAULT '',
    notes        TEXT NOT NULL DEFAULT '',
    created_at   timestamptz NOT NULL DEFAULT now()
);