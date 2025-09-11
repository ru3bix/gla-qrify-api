package routes

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/libkush/gla-qrify-api/models"
	"github.com/libkush/gla-qrify-api/utils"
	"github.com/skip2/go-qrcode"
	"go.uber.org/zap"
)

// AdminRoutes sets up all admin-related routes
func AdminRoutes(router *gin.RouterGroup, pool *pgxpool.Pool) {
	router.GET("/qr/:attendee_id", GenerateQRCode(pool))
	router.GET("/token/:attendee_id", GenerateJWTToken(pool))
	router.POST("/attendees", AddAttendee(pool))
}

// GenerateQRCode generates a QR code containing the JWT for a specific attendee
func GenerateQRCode(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		logger := utils.GetLogger()
		attendeeID := c.Param("attendee_id")

		if attendeeID == "" {
			logger.Warn("QR code generation failed: missing attendee ID")
			c.JSON(http.StatusBadRequest, gin.H{"error": "Attendee ID is required"})
			return
		}

		logger.Info("Generating QR code", zap.String("attendee_id", attendeeID))

		// Fetch attendee from database
		var attendee models.Attendee
		query := `
			SELECT id, full_name, phone_number, has_dance_access, has_dinner_access, 
			       created_at, updated_at, venue_entry_at, refreshment_claimed_at, dinner_claimed_at
			FROM attendees 
			WHERE id = $1
		`

		err := pool.QueryRow(context.Background(), query, attendeeID).Scan(
			&attendee.ID, &attendee.FullName, &attendee.PhoneNumber,
			&attendee.HasDanceAccess, &attendee.HasDinnerAccess,
			&attendee.CreatedAt, &attendee.UpdatedAt,
			&attendee.VenueEntryAt, &attendee.RefreshmentClaimedAt, &attendee.DinnerClaimedAt,
		)

		if err == pgx.ErrNoRows {
			logger.Warn("Attendee not found for QR generation", zap.String("attendee_id", attendeeID))
			c.JSON(http.StatusNotFound, gin.H{"error": "Attendee not found"})
			return
		}
		if err != nil {
			logger.Error("Database error during attendee lookup", zap.String("attendee_id", attendeeID), zap.Error(err))
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}

		// Generate JWT for the attendee (30 day expiration)
		jwt, err := utils.GenerateJWT(attendee, 30*24*time.Hour)
		if err != nil {
			logger.Error("Failed to generate JWT", zap.String("attendee_id", attendeeID), zap.Error(err))
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate JWT"})
			return
		}

		// Generate QR code from JWT
		qrCode, err := qrcode.Encode(jwt, qrcode.Medium, 256)
		if err != nil {
			logger.Error("Failed to generate QR code", zap.String("attendee_id", attendeeID), zap.Error(err))
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate QR code"})
			return
		}

		logger.Info("QR code generated successfully", zap.String("attendee_id", attendeeID), zap.String("attendee_name", attendee.FullName))

		// Set response headers for image
		c.Header("Content-Type", "image/png")
		c.Header("Content-Disposition", "inline; filename=qr-"+attendeeID+".png")

		// Return QR code as PNG image
		c.Data(http.StatusOK, "image/png", qrCode)
	}
}

// GenerateJWTToken generates a JWT token for a specific attendee and returns it as JSON
func GenerateJWTToken(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		attendeeID := c.Param("attendee_id")
		if attendeeID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Attendee ID is required"})
			return
		}

		// Fetch attendee from database
		var attendee models.Attendee
		query := `
			SELECT id, full_name, phone_number, has_dance_access, has_dinner_access, 
			       created_at, updated_at, venue_entry_at, refreshment_claimed_at, dinner_claimed_at
			FROM attendees 
			WHERE id = $1
		`

		err := pool.QueryRow(context.Background(), query, attendeeID).Scan(
			&attendee.ID, &attendee.FullName, &attendee.PhoneNumber,
			&attendee.HasDanceAccess, &attendee.HasDinnerAccess,
			&attendee.CreatedAt, &attendee.UpdatedAt,
			&attendee.VenueEntryAt, &attendee.RefreshmentClaimedAt, &attendee.DinnerClaimedAt,
		)

		if err == pgx.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Attendee not found"})
			return
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
			return
		}

		// Generate JWT for the attendee (24 hour expiration)
		jwt, err := utils.GenerateJWT(attendee, 24*time.Hour)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate JWT"})
			return
		}

		// Return JWT as JSON
		c.JSON(http.StatusOK, gin.H{
			"attendee_id":   attendee.ID,
			"attendee_name": attendee.FullName,
			"token":         jwt,
			"expires_in":    "24h",
		})
	}
}

// AddAttendee creates a new attendee in the database
func AddAttendee(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var attendee models.Attendee

		// Bind JSON request to attendee struct
		if err := c.ShouldBindJSON(&attendee); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON format", "details": err.Error()})
			return
		}

		// Validate required fields
		if attendee.ID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Attendee ID is required"})
			return
		}
		if attendee.FullName == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Full name is required"})
			return
		}
		if attendee.PhoneNumber == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Phone number is required"})
			return
		}

		// Insert attendee into database
		query := `
			INSERT INTO attendees (id, full_name, phone_number, has_dance_access, has_dinner_access, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
			RETURNING id, full_name, phone_number, has_dance_access, has_dinner_access, created_at, updated_at
		`

		var createdAttendee models.Attendee
		err := pool.QueryRow(context.Background(), query,
			attendee.ID, attendee.FullName, attendee.PhoneNumber,
			attendee.HasDanceAccess, attendee.HasDinnerAccess,
		).Scan(
			&createdAttendee.ID, &createdAttendee.FullName, &createdAttendee.PhoneNumber,
			&createdAttendee.HasDanceAccess, &createdAttendee.HasDinnerAccess,
			&createdAttendee.CreatedAt, &createdAttendee.UpdatedAt,
		)

		if err != nil {
			// Check if it's a duplicate key error
			if err.Error() == "UNIQUE constraint failed" || err.Error() == "duplicate key value violates unique constraint" {
				c.JSON(http.StatusConflict, gin.H{"error": "Attendee with this ID already exists"})
				return
			}
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create attendee", "details": err.Error()})
			return
		}

		// Return created attendee
		c.JSON(http.StatusCreated, gin.H{
			"message":  "Attendee created successfully",
			"attendee": createdAttendee,
		})
	}
}
