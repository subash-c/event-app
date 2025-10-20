package main

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/mattn/go-sqlite3" // registers the "sqlite3" driver with database/sql

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/sqlite"
	"github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Please provide a migration command. up or down")
	}

	command := os.Args[1]

	db, err := sql.Open("sqlite3", "./data.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	instance, err := sqlite.WithInstance(db, &sqlite.Config{})
	if err != nil {
		log.Fatal(err)
	}

	fScr, err := (&file.File{}).Open("cmd/migrate/migrations")
	if err != nil {
		log.Fatal(err)
	}

	m, err := migrate.NewWithInstance(
		"file",
		fScr,
		"sqlite3",
		instance,
	)
	if err != nil {
		log.Fatal(err)
	}

	switch command {
	case "up":
		err = m.Up()
		if err == migrate.ErrNoChange {
			log.Println("No migrations to apply (already up-to-date).")
		} else if err != nil {
			log.Fatal(err)
		} else {
			log.Println("Migration up completed.")
		}
	case "down":
		err = m.Down()
		if err == migrate.ErrNoChange {
			log.Println("No migrations to roll back (at base version).")
		} else if err != nil {
			log.Fatal(err)
		} else {
			log.Println("Migration down completed.")
		}
	default:
		log.Fatalf("Unknown command: %s. Use 'up' or 'down'.", command)
	}
}
