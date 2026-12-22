-- Reservas. Las fechas son segundos Unix.
-- SQLite no tiene restricciones de exclusión: los cruces los evita el
-- repository dentro de una transacción, con una sola conexión.
CREATE TABLE bookings (
    id             INTEGER PRIMARY KEY,
    space_id       BIGINT NOT NULL REFERENCES spaces (id),
    user_id        BIGINT NOT NULL REFERENCES users (id),
    starts_at      BIGINT NOT NULL,
    ends_at        BIGINT NOT NULL,
    status         TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'cancelled')),
    price_per_hour BIGINT NOT NULL CHECK (price_per_hour >= 0),
    total_price    BIGINT NOT NULL CHECK (total_price >= 0),
    CHECK (ends_at > starts_at)
);

CREATE INDEX bookings_space_id ON bookings (space_id, starts_at);
CREATE INDEX bookings_user_id ON bookings (user_id);
