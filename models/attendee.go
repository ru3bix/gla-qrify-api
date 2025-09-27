package models

import "time"

type Attendee struct {
	ID                   string     `json:"id" db:"id"`
	FullName             string     `json:"full_name" db:"full_name"`
	PhoneNumber          string     `json:"phone_number" db:"phone_number"`
	HasDanceAccess       bool       `json:"has_dance_access" db:"has_dance_access"`
	HasDinnerAccess      bool       `json:"has_dinner_access" db:"has_dinner_access"`
	CreatedAt            time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at" db:"updated_at"`
	VenueEntryAt         *time.Time `json:"venue_entry_at,omitempty" db:"venue_entry_at"`
	RefreshmentClaimedAt *time.Time `json:"refreshment_claimed_at,omitempty" db:"refreshment_claimed_at"`
	DinnerEntryAt        *time.Time `json:"dinner_entry_at,omitempty" db:"dinner_entry_at"`
	DinnerClaimedAt      *time.Time `json:"dinner_claimed_at,omitempty" db:"dinner_claimed_at"`
}

type AttendeeStats struct {
	TotalAttendees            int `json:"total_attendees" db:"total_attendees"`
	AttendeesWithDanceAccess  int `json:"attendees_with_dance_access" db:"attendees_with_dance_access"`
	AttendeesWithDinnerAccess int `json:"attendees_with_dinner_access" db:"attendees_with_dinner_access"`
	DanceEntries              int `json:"dance_entries" db:"dance_entries"`
	RefreshmentsClaimed       int `json:"refreshments_claimed" db:"refreshments_claimed"`
	DinnersServed             int `json:"dinners_served" db:"dinners_served"`
}
