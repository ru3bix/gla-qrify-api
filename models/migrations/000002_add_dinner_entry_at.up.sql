-- Add dinner_entry_at column to attendees table
ALTER TABLE attendees ADD COLUMN IF NOT EXISTS dinner_entry_at TIMESTAMPTZ;