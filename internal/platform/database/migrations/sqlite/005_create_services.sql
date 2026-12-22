-- Servicios adicionales de cada sede y los pedidos en cada reserva.
CREATE TABLE services (
    id          INTEGER PRIMARY KEY,
    branch_id   BIGINT NOT NULL REFERENCES branches (id),
    name        TEXT NOT NULL,
    description TEXT NOT NULL,
    price       BIGINT NOT NULL CHECK (price >= 0),
    active      BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE booking_services (
    booking_id BIGINT NOT NULL REFERENCES bookings (id),
    service_id BIGINT NOT NULL REFERENCES services (id),
    quantity   INTEGER NOT NULL CHECK (quantity BETWEEN 1 AND 10),
    -- Precio al añadir el servicio, en centavos de dólar.
    unit_price BIGINT NOT NULL CHECK (unit_price >= 0),
    PRIMARY KEY (booking_id, service_id)
);

CREATE INDEX services_branch_id ON services (branch_id);
