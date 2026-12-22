-- Quién canceló la reserva. Antes solo podían cancelar los miembros.
ALTER TABLE bookings ADD COLUMN cancelled_by TEXT CHECK (cancelled_by IN ('member', 'admin'));
UPDATE bookings SET cancelled_by = 'member' WHERE status = 'cancelled';
