-- Coworkings, sedes y espacios.
CREATE TABLE coworkings (
    id   INTEGER PRIMARY KEY,
    name TEXT NOT NULL
);

CREATE TABLE branches (
    id           INTEGER PRIMARY KEY,
    coworking_id BIGINT NOT NULL REFERENCES coworkings (id),
    name         TEXT NOT NULL,
    address      TEXT NOT NULL,
    timezone     TEXT NOT NULL,
    opening_hour INTEGER NOT NULL CHECK (opening_hour BETWEEN 0 AND 23),
    closing_hour INTEGER NOT NULL CHECK (closing_hour BETWEEN 1 AND 24),
    CHECK (closing_hour > opening_hour)
);

CREATE TABLE spaces (
    id             INTEGER PRIMARY KEY,
    branch_id      BIGINT NOT NULL REFERENCES branches (id),
    name           TEXT NOT NULL,
    type           TEXT NOT NULL CHECK (type IN ('desk', 'meeting_room', 'private_office')),
    description    TEXT NOT NULL,
    capacity       INTEGER NOT NULL CHECK (capacity > 0),
    price_per_hour BIGINT NOT NULL CHECK (price_per_hour >= 0),
    active         BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE INDEX branches_coworking_id ON branches (coworking_id);
CREATE INDEX spaces_branch_id ON spaces (branch_id);
