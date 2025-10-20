package main

import (
	"database/sql"
	database "event-app/cmd/internal"
	"event-app/cmd/internal/env"
	docs "event-app/docs"
	"log"

	_ "github.com/joho/godotenv/autoload"
)

// @title Event App API
// @version 1.0
// @description This is a sample server for an event management application.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email api-support@example.com

type application struct {
	port      int
	jwtSecret string
	models    database.Models
}

func main() {
	db, err := sql.Open("sqlite3", "./data.db")
	if err != nil {
		// panic(err)
		log.Fatal(err)
	}
	defer db.Close()

	models := database.NewModels(db)

	app := &application{
		port:      env.GetEnvInt("PORT", 8080),
		jwtSecret: env.GetEnvString("JWT_SECRET", "mysecret"),
		models:    models,
	}

	// Ensure BasePath set (regen may overwrite docs.go, but runtime can override)
	docs.SwaggerInfo.BasePath = "/api/v1"
	log.Printf("Swagger basePath: %s", docs.SwaggerInfo.BasePath)
	if spec := docs.SwaggerInfo.ReadDoc(); spec == "" {
		log.Println("WARNING: empty swagger spec (ReadDoc())")
	} else {
		peek := spec
		if len(peek) > 120 {
			peek = peek[:120]
		}
		log.Printf("Swagger spec first 120 chars: %s", peek)
	}

	if err := app.serve(); err != nil {
		log.Fatal(err)
	}
}
