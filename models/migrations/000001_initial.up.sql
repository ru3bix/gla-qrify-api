-- Create users table
CREATE TABLE IF NOT EXISTS attendees (
    id CHAR(9) PRIMARY KEY,
    full_name VARCHAR(255) NOT NULL,
    phone_number VARCHAR(15) UNIQUE NOT NULL,
    has_dance_access BOOLEAN NOT NULL DEFAULT FALSE,
    has_dinner_access BOOLEAN NOT NULL DEFAULT FALSE,

    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),

    venue_entry_at TIMESTAMPTZ,         -- Set when they first enter the venue
    refreshment_claimed_at TIMESTAMPTZ,  -- Set when they collect refreshments
    dinner_claimed_at TIMESTAMPTZ,       -- Set when they are served dinner

    CONSTRAINT chk_phone_number_length CHECK (LENGTH(REGEXP_REPLACE(phone_number, '[^0-9]', '', 'g')) >= 10)
);

-- Create shared function for updating timestamps
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger for attendees table
CREATE TRIGGER update_attendees_updated_at
    BEFORE UPDATE ON attendees
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Create index on full_name for faster lookups
CREATE INDEX idx_attendees_full_name ON attendees(full_name);
-- Create index on has_dance_access for filtering
CREATE INDEX idx_attendees_has_dance_access ON attendees(has_dance_access);
-- Create index on has_dinner_access for filtering
CREATE INDEX idx_attendees_has_dinner_access ON attendees(has_dinner_access);