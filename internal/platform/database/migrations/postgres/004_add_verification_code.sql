-- Código que va dentro del QR. Las reservas anteriores reciben uno al azar.
ALTER TABLE bookings ADD COLUMN verification_code TEXT;
UPDATE bookings SET verification_code = upper(replace(gen_random_uuid()::text, '-', ''));
CREATE UNIQUE INDEX bookings_verification_code ON bookings (verification_code);
