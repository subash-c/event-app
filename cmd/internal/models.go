package database

import (
	"database/sql"
	"event-app/cmd/internal/database"
)

type Models struct {
	Users    database.UserModel
	Events   database.EventModel
	Attendees database.AttendeeModel
}

func NewModels(db *sql.DB) Models {
	return Models{
		Users:    database.UserModel{DB: db},
		Events:   database.EventModel{DB: db},
		Attendees: database.AttendeeModel{DB: db},
	}
}
