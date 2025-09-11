DROP INDEX IF EXISTS idx_attendees_full_name;
DROP INDEX IF EXISTS idx_attendees_has_dance_access;
DROP INDEX IF EXISTS idx_attendees_has_dinner_access;
DROP TRIGGER IF EXISTS update_attendees_updated_at ON attendees;
DROP FUNCTION IF EXISTS update_updated_at_column();
DROP TABLE IF EXISTS attendees;