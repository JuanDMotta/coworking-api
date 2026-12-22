-- Usuarios. Solo los admins pertenecen a un coworking.
CREATE TABLE users (
    id            INTEGER PRIMARY KEY,
    name          TEXT NOT NULL,
    email         TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role          TEXT NOT NULL CHECK (role IN ('member', 'admin')),
    status        TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'blocked')),
    coworking_id  BIGINT REFERENCES coworkings (id),
    CHECK ((role = 'admin') = (coworking_id IS NOT NULL))
);
