package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	_ "github.com/mattn/go-sqlite3"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func (app *application) routes() http.Handler {
	g := gin.Default()

	v1 := g.Group("/api/v1")
	{
		v1.GET("/events", app.listEvents)
		
		v1.GET("/events/:id", app.getEvent)
		
		

		v1.POST("/auth/users", app.registerUser)
		
		v1.GET("/user/:userId/events", app.ListUserEvents)

		
		v1.GET("/events/:id/attendees", app.ListEventAttendees)
		

	}

	authGroup := g.Group("/")
	authGroup.Use(app.AuthMiddleware())
	{
		authGroup.POST("/events", app.createEvent)
		authGroup.GET("/auth/user/:userId", app.getUser)
		authGroup.POST("/events/:id/attendees", app.AddAttendeeToEvent)
		authGroup.DELETE("/events/:id/attendees/:userId", app.RemoveAttendeeFromEvent)
		authGroup.PUT("/events/:id", app.updateEvent)
		authGroup.DELETE("/events/:id", app.deleteEvent)

		v1.POST("/auth/login", app.loginUser)

	}
	// docs.SwaggerInfo.BasePath = "/api/v1"
	g.GET("/swagger/*any", func(c *gin.Context) {
		if c.Request.RequestURI == "/swagger/" {
			c.Redirect(302, "/swagger/index.html")
			return
		}
		ginSwagger.WrapHandler(swaggerFiles.Handler, ginSwagger.URL("http://localhost:8080/swagger/doc.json"))(c)
	})
	return g
}