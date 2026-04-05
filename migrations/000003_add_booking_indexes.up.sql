CREATE INDEX IF NOT EXISTS idx_bookings_user_id ON bookings (user_id);
CREATE INDEX IF NOT EXISTS idx_bookings_slot_id ON bookings (slot_id);
CREATE INDEX IF NOT EXISTS idx_bookings_status ON bookings (status);