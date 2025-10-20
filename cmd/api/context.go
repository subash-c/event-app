package main

import (
	database "event-app/cmd/internal/database"

	"github.com/gin-gonic/gin"
)


func (app *application) GzzetUserFromContext(c *gin.Context) *database.User {
	userInterface, exists := c.Get("user")
	if !exists {
		return &database.User{}
	}

	user, ok := userInterface.(*database.User)
	if !ok {
		return &database.User{}
	}

	return user
}