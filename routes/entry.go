package routes

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/libkush/gla-qrify-api/models"
	"github.com/libkush/gla-qrify-api/queries"
	"github.com/libkush/gla-qrify-api/utils"
	"go.uber.org/zap"
)

// EntryRoutes sets up all entry-related routes
func EntryRoutes(router *gin.RouterGroup, pool *pgxpool.Pool) {
	router.POST("/venue/dance", MarkVenueEntryForDance(pool))
	router.POST("/venue/dinner", MarkDinnerEntryAccess(pool))
	router.POST("/refreshment", MarkRefreshmentEntry(pool))
	router.POST("/dinner", MarkDinnerEntry(pool))
}

// MarkVenueEntryForDance marks venue entry for attendees with dance access
func MarkVenueEntryForDance(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		logger := utils.GetLogger()

		attendeeID, exists := c.Get("attendee_id")
		if !exists {
			logger.Warn("Venue entry attempt without attendee ID in context")
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Attendee ID not found in context"})
			return
		}

		logger.Info("Processing venue entry for dance", zap.String("attendee_id", attendeeID.(string)))

		hasDanceAccess, exists := c.Get("has_dance_access")
		if !exists || !hasDanceAccess.(bool) {
			logger.Warn("Venue entry denied: no dance access", zap.String("attendee_id", attendeeID.(string)))
			c.JSON(http.StatusForbidden, gin.H{"error": "Access denied: No dance access"})
			return
		}

		// Check if attendee is eligible for venue entry
		var attendee models.Attendee
		err := pool.QueryRow(context.Background(), queries.CheckVenueEntryEligibilityQuery, attendeeID).Scan(
			&attendee.ID, &attendee.FullName, &attendee.PhoneNumber,
			&attendee.HasDanceAccess, &attendee.HasDinnerAccess,
			&attendee.CreatedAt, &attendee.UpdatedAt,
			&attendee.VenueEntryAt, &attendee.RefreshmentClaimedAt, &attendee.DinnerClaimedAt,
		)

		if err == pgx.ErrNoRows {
			c.JSON(http.StatusConflict, gin.H{"error": "Already entered venue or attendee not found"})
			return
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}

		// Mark venue entry
		var entryResult struct {
			ID           string    `db:"id"`
			FullName     string    `db:"full_name"`
			VenueEntryAt time.Time `db:"venue_entry_at"`
		}

		err = pool.QueryRow(context.Background(), queries.MarkVenueEntryQuery, attendeeID).Scan(
			&entryResult.ID, &entryResult.FullName, &entryResult.VenueEntryAt,
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to mark venue entry"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message":        "Venue entry marked successfully",
			"attendee_id":    entryResult.ID,
			"attendee_name":  entryResult.FullName,
			"venue_entry_at": entryResult.VenueEntryAt,
		})
	}
}

// MarkRefreshmentEntry marks refreshment entry for attendees with dance access
func MarkRefreshmentEntry(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		attendeeID, exists := c.Get("attendee_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Attendee ID not found in context"})
			return
		}

		hasDanceAccess, exists := c.Get("has_dance_access")
		if !exists || !hasDanceAccess.(bool) {
			c.JSON(http.StatusForbidden, gin.H{"error": "Access denied: No dance access"})
			return
		}

		// Check if attendee is eligible for refreshments
		var attendee models.Attendee
		err := pool.QueryRow(context.Background(), queries.CheckRefreshmentEligibilityQuery, attendeeID).Scan(
			&attendee.ID, &attendee.FullName, &attendee.PhoneNumber,
			&attendee.HasDanceAccess, &attendee.HasDinnerAccess,
			&attendee.CreatedAt, &attendee.UpdatedAt,
			&attendee.VenueEntryAt, &attendee.RefreshmentClaimedAt, &attendee.DinnerClaimedAt,
		)

		if err == pgx.ErrNoRows {
			c.JSON(http.StatusConflict, gin.H{"error": "Not eligible for refreshments or already claimed"})
			return
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}

		// Mark refreshment claimed
		var refreshmentResult struct {
			ID                   string    `db:"id"`
			FullName             string    `db:"full_name"`
			RefreshmentClaimedAt time.Time `db:"refreshment_claimed_at"`
		}

		err = pool.QueryRow(context.Background(), queries.MarkRefreshmentClaimedQuery, attendeeID).Scan(
			&refreshmentResult.ID, &refreshmentResult.FullName, &refreshmentResult.RefreshmentClaimedAt,
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to mark refreshment entry"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message":                "Refreshment entry marked successfully",
			"attendee_id":            refreshmentResult.ID,
			"attendee_name":          refreshmentResult.FullName,
			"refreshment_claimed_at": refreshmentResult.RefreshmentClaimedAt,
		})
	}
}

// MarkDinnerEntryAccess marks dinner entry for attendees with dinner access
func MarkDinnerEntryAccess(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		logger := utils.GetLogger()

		attendeeID, exists := c.Get("attendee_id")
		if !exists {
			logger.Warn("Dinner entry attempt without attendee ID in context")
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Attendee ID not found in context"})
			return
		}

		logger.Info("Processing dinner entry access", zap.String("attendee_id", attendeeID.(string)))

		hasDinnerAccess, exists := c.Get("has_dinner_access")
		if !exists || !hasDinnerAccess.(bool) {
			logger.Warn("Dinner entry denied: no dinner access", zap.String("attendee_id", attendeeID.(string)))
			c.JSON(http.StatusForbidden, gin.H{"error": "Access denied: No dinner access"})
			return
		}

		// Check if attendee is eligible for dinner entry
		var attendee models.Attendee
		err := pool.QueryRow(context.Background(), queries.CheckDinnerEntryEligibilityQuery, attendeeID).Scan(
			&attendee.ID, &attendee.FullName, &attendee.PhoneNumber,
			&attendee.HasDanceAccess, &attendee.HasDinnerAccess,
			&attendee.CreatedAt, &attendee.UpdatedAt,
			&attendee.VenueEntryAt, &attendee.RefreshmentClaimedAt, &attendee.DinnerEntryAt, &attendee.DinnerClaimedAt,
		)

		if err == pgx.ErrNoRows {
			c.JSON(http.StatusConflict, gin.H{"error": "Not eligible for dinner entry or already entered"})
			return
		}
		if err != nil {
			logger.Error("Database error checking dinner entry eligibility", zap.Error(err), zap.String("attendee_id", attendeeID.(string)))
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}

		// Mark dinner entry
		var entryResult struct {
			ID            string    `db:"id"`
			FullName      string    `db:"full_name"`
			DinnerEntryAt time.Time `db:"dinner_entry_at"`
			VenueEntryAt  time.Time `db:"venue_entry_at"`
		}

		err = pool.QueryRow(context.Background(), queries.MarkDinnerEntryQuery, attendeeID).Scan(
			&entryResult.ID, &entryResult.FullName, &entryResult.DinnerEntryAt,
		)

		if err != nil {
			logger.Error("Failed to mark dinner entry", zap.Error(err), zap.String("attendee_id", attendeeID.(string)))
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to mark dinner entry"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message":         "Dinner entry marked successfully",
			"attendee_id":     entryResult.ID,
			"attendee_name":   entryResult.FullName,
			"dinner_entry_at": entryResult.DinnerEntryAt,
		})
	}
}

// MarkDinnerEntry marks dinner claiming for attendees who have already entered the dinner area
// Also updates venue entry timestamp if not already set
func MarkDinnerEntry(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		logger := utils.GetLogger()

		attendeeID, exists := c.Get("attendee_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Attendee ID not found in context"})
			return
		}

		logger.Info("Processing dinner claiming", zap.String("attendee_id", attendeeID.(string)))

		hasDinnerAccess, exists := c.Get("has_dinner_access")
		if !exists || !hasDinnerAccess.(bool) {
			logger.Warn("Dinner claiming denied: no dinner access", zap.String("attendee_id", attendeeID.(string)))
			c.JSON(http.StatusForbidden, gin.H{"error": "Access denied: No dinner access"})
			return
		}

		// Check if attendee is eligible for dinner claiming (must have entered dinner area first)
		var attendee models.Attendee
		err := pool.QueryRow(context.Background(), queries.CheckDinnerEligibilityQuery, attendeeID).Scan(
			&attendee.ID, &attendee.FullName, &attendee.PhoneNumber,
			&attendee.HasDanceAccess, &attendee.HasDinnerAccess,
			&attendee.CreatedAt, &attendee.UpdatedAt,
			&attendee.VenueEntryAt, &attendee.RefreshmentClaimedAt, &attendee.DinnerEntryAt, &attendee.DinnerClaimedAt,
		)

		if err == pgx.ErrNoRows {
			c.JSON(http.StatusConflict, gin.H{"error": "Not eligible for dinner claiming or already claimed. Must enter dinner area first."})
			return
		}
		if err != nil {
			logger.Error("Database error checking dinner eligibility", zap.Error(err), zap.String("attendee_id", attendeeID.(string)))
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}

		// Mark dinner claimed
		var dinnerResult struct {
			ID              string    `db:"id"`
			FullName        string    `db:"full_name"`
			DinnerEntryAt   time.Time `db:"dinner_entry_at"`
			DinnerClaimedAt time.Time `db:"dinner_claimed_at"`
			VenueEntryAt    time.Time `db:"venue_entry_at"`
		}

		err = pool.QueryRow(context.Background(), queries.MarkDinnerClaimedQuery, attendeeID).Scan(
			&dinnerResult.ID, &dinnerResult.FullName, &dinnerResult.DinnerClaimedAt,
		)

		if err != nil {
			logger.Error("Failed to mark dinner claiming", zap.Error(err), zap.String("attendee_id", attendeeID.(string)))
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to mark dinner claiming"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message":           "Dinner claimed successfully",
			"attendee_id":       dinnerResult.ID,
			"attendee_name":     dinnerResult.FullName,
			"dinner_claimed_at": dinnerResult.DinnerClaimedAt,
		})
	}
}
