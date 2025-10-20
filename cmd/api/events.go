package main

import (
	"database/sql"
	"event-app/cmd/internal/database"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// CreateEvent godoc
// @Summary Create a new event
// @Description Create a new event with the provided details
// @Tags events
// @Accept json
// @Produce json
// @Param event body database.Event true "Event to create"
// @Success 201 {object} database.Event
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /events [post]
func (app *application) createEvent(c *gin.Context) {
	event := database.Event{}
	if err := c.ShouldBindJSON(&event); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		log.Printf("Error binding JSON: %v", err)
		return
	}

	userId, err := app.models.Users.GetUserByID(event.OwnerID)
	if err != nil || userId == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Owner user not found"})
		return
	}

	err = app.models.Events.Insert(&event)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create event"})
		log.Printf("Error inserting event: %v", err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"event": event})
}

// GetEvent godoc
// @Summary Get an event by ID
// @Description Retrieve an event by its ID
// @Tags events
// @Accept json
// @Produce json
// @Param id path int true "Event ID"
// @Success 200 {object} database.Event
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /events/{id} [get]
func (app *application) getEvent(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
		log.Printf("Error converting event ID: %v", err)
		return
	}

	event, err := app.models.Events.GetByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Event not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve event"})
			log.Printf("Error retrieving event: %v", err)
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"event": event})
}

// ListEvents godoc
// @Summary List all events
// @Description Retrieve a list of all events
// @Tags events
// @Accept json
// @Produce json
// @Success 200 {array} database.Event
// @Failure 500 {object} map[string]string
// @Router /events [get]
func (app *application) listEvents(c *gin.Context) {
	events, err := app.models.Events.ListEvents()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list events"})
		log.Printf("Error listing events: %v", err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"events": events})
}
// UpdateEvent godoc
// @Summary Update an existing event
// @Description Update an event with the provided details
// @Tags events
// @Accept json
// @Produce json
// @Param id path int true "Event ID"
// @Param event body database.Event true "Event to update"
// @Success 200 {object} database.Event
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /events/{id} [put]
func (app *application) updateEvent(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
		log.Printf("Error converting event ID: %v", err)
		return
	}

	event, err := app.models.Events.GetByID(id)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Event not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve event"})
			log.Printf("Error retrieving event: %v", err)
		}
		return
	}

	if err := c.ShouldBindJSON(&event); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		log.Printf("Error binding JSON: %v", err)
		return
	}

	err = app.models.Events.Update(event)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update event"})
		log.Printf("Error updating event: %v", err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"event": event})
}

// DeleteEvent godoc
// @Summary Delete an event by ID
// @Description Delete an event by its ID
// @Tags events
// @Accept json
// @Produce json
// @Param id path int true "Event ID"
// @Success 204 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /events/{id} [delete]
func (app *application) deleteEvent(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid event ID"})
		log.Printf("Error converting event ID: %v", err)
		return
	}

	err = app.models.Events.DeleteByID(id)
	log.Printf("Error deleting event: %v", err)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "Event not found"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete event"})
			log.Printf("Error deleting event: %v", err)
		}
		return
	}

	c.JSON(http.StatusNoContent, gin.H{"message": "Event deleted successfully"})
}