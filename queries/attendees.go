package queries

const (
	CheckDinnerEntryEligibilityQuery = `
		SELECT id, full_name, phone_number, has_dance_access, has_dinner_access, 
		       created_at, updated_at, venue_entry_at, refreshment_claimed_at, dinner_entry_at, dinner_claimed_at 
		FROM attendees 
		WHERE id = $1 
		  AND has_dinner_access = true 
		  AND dinner_entry_at IS NULL
	`

	MarkDinnerEntryQuery = `
		UPDATE attendees 
		SET dinner_entry_at = NOW()
		WHERE id = $1 
		  AND has_dinner_access = true 
		  AND dinner_entry_at IS NULL
		RETURNING id, full_name, dinner_entry_at
	`

	// CheckDinnerEligibilityQuery checks if an attendee can enter for dinner
	// Returns the attendee record if they have dinner access and haven't already claimed it
	CheckDinnerEligibilityQuery = `
		SELECT id, full_name, phone_number, has_dance_access, has_dinner_access, 
		       created_at, updated_at, venue_entry_at, refreshment_claimed_at, dinner_entry_at, dinner_claimed_at
		FROM attendees 
		WHERE id = $1 
		  AND has_dinner_access = true 
		  AND dinner_claimed_at IS NULL 
		  AND dinner_entry_at IS NOT NULL
	`

	// MarkDinnerClaimedQuery updates the dinner_claimed_at timestamp for an attendee
	// Also sets venue_entry_at if it's null (for dinner-only attendees)
	MarkDinnerClaimedQuery = `
		UPDATE attendees 
		SET dinner_claimed_at = NOW()
		WHERE id = $1 
		  AND has_dinner_access = true 
		  AND dinner_claimed_at IS NULL 
		  AND dinner_entry_at IS NOT NULL 
		RETURNING id, full_name, dinner_claimed_at
	`

	// CheckVenueEntryEligibilityQuery checks if an attendee can enter the venue
	// Returns the attendee record if they exist and haven't already entered
	CheckVenueEntryEligibilityQuery = `
		SELECT id, full_name, phone_number, has_dance_access, has_dinner_access, 
		       created_at, updated_at, venue_entry_at, refreshment_claimed_at, dinner_claimed_at
		FROM attendees 
		WHERE id = $1 
		  AND has_dance_access = true
		  AND venue_entry_at IS NULL
	`

	// MarkVenueEntryQuery updates the venue_entry_at timestamp for an attendee
	MarkVenueEntryQuery = `
		UPDATE attendees 
		SET venue_entry_at = NOW() 
		WHERE id = $1 
		  AND has_dance_access = true
		  AND venue_entry_at IS NULL
		RETURNING id, full_name, venue_entry_at
	`

	// CheckRefreshmentEligibilityQuery checks if an attendee can get refreshments
	// Returns the attendee record if they have dance access, haven't already claimed refreshments, and have entered the venue
	CheckRefreshmentEligibilityQuery = `
		SELECT id, full_name, phone_number, has_dance_access, has_dinner_access, 
		       created_at, updated_at, venue_entry_at, refreshment_claimed_at, dinner_claimed_at
		FROM attendees 
		WHERE id = $1 
		  AND has_dance_access = true 
		  AND refreshment_claimed_at IS NULL
		  AND venue_entry_at IS NOT NULL
	`

	// MarkRefreshmentClaimedQuery updates the refreshment_claimed_at timestamp for an attendee
	MarkRefreshmentClaimedQuery = `
		UPDATE attendees 
		SET refreshment_claimed_at = NOW() 
		WHERE id = $1 
		  AND has_dance_access = true 
		  AND refreshment_claimed_at IS NULL
		  AND venue_entry_at IS NOT NULL
		RETURNING id, full_name, refreshment_claimed_at
	`
)
