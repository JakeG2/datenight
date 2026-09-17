CREATE TABLE date_plans (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    title      TEXT NOT NULL,
    notes      TEXT NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE date_plan_stops (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    date_plan_id  BIGINT NOT NULL REFERENCES date_plans(id) ON DELETE CASCADE,
    restaurant_id BIGINT NOT NULL REFERENCES restaurants(id) ON DELETE CASCADE,
    position      INT NOT NULL,
    UNIQUE (date_plan_id, position),
    UNIQUE (date_plan_id, restaurant_id)
);