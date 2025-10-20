package main

import (
	"event-app/cmd/internal/database"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type addAttendeePayload struct {
	UserID int `json:"userId" binding:"required"`
}
// AddAttendeeToEvent godoc
// @Summary Add an attendee to an event
// @Description Add a user as an attendee to a specific event
// @Tags attendees
// @Accept json
// @Produce json
// @Param id path int true "Event ID"
// @Param attendee body addAttendeePayload true "Attendee to add"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
func (app *application) AddAttendeeToEvent(c *gin.Context) {
	userEventId, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
		return
	}

	payload := addAttendeePayload{}

	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	fmt.Println("Payload UserID:", payload.UserID, payload)

	eventId, err := app.models.Events.GetByID(userEventId)
	if err != nil || eventId == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Event not found"})
		return
	}
	userId, err := app.models.Users.GetUserByID(payload.UserID)
	if err != nil || userId == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	existingAttendees, err := app.models.Attendees.VerifyUserIsInAttendees(userId.ID, eventId.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check existing attendee"})
		return
	}
	if existingAttendees {
		c.JSON(http.StatusConflict, gin.H{"error": "User is already an attendee of this event"})
		return
	}

	attendee := database.Attendee{
		EventID: eventId.ID,
		UserID:  userId.ID,
	}

	user, err := app.models.Attendees.AddAttendeeToEvent(&attendee)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add attendee"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Attendee added successfully", "User": user})
}

// ListEventAttendees godoc
// @Summary List all attendees of an event
// @Description Retrieve a list of all attendees for a specific event
// @Tags attendees
// @Accept json
// @Produce json
// @Param id path int true "Event ID"
// @Success 200 {array} database.User
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
func (app *application) ListEventAttendees(c *gin.Context) {
	eventId, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
		return
	}

	_, err = app.models.Events.GetByID(eventId)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Event not found"})
		return
	}

	attendees, err := app.models.Attendees.GetAttendeesFromEvent(eventId)
	fmt.Println("Attendees:", attendees)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve attendees"})
		return
	}

	if len(attendees) == 0 {
		c.JSON(http.StatusOK, gin.H{"message": []string{}})
		return
	}

	c.JSON(http.StatusOK, gin.H{"attendees": attendees})
}

// RemoveAttendeeFromEvent godoc
// @Summary Remove an attendee from an event
// @Description Remove a user from the attendees of a specific event
// @Tags attendees
// @Accept json
// @Produce json
// @Param id path int true "Event ID"
// @Param userId path int true "User ID"
// @Success 204 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
func (app *application) RemoveAttendeeFromEvent(c *gin.Context) {
	eventId, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
		return
	}

	userId, err := strconv.Atoi(c.Param("userId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	isDeleted, err := app.models.Attendees.Remove(eventId, userId)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to remove attendee"})
		return
	}
	if !isDeleted {
		c.JSON(http.StatusNotFound, gin.H{"error": "Attendee not found for this event"})
		return
	}

	c.JSON(http.StatusNoContent, gin.H{"message": "Attendee removed successfully"})
}
