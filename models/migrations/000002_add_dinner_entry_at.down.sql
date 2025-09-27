-- Remove dinner_entry_at column from attendees table
ALTER TABLE attendees DROP COLUMN IF EXISTS dinner_entry_at;