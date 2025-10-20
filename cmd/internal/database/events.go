package database

import (
	"context"
	"database/sql"
	"time"
)

type EventModel struct {
	DB *sql.DB
}

type Event struct {
	ID          int    `json:"id"`
	OwnerID     int    `json:"ownerId" binding:"required"`
	Title       string `json:"title" binding:"required,min=3,max=100"`
	Description string `json:"description" binding:"required,min=10,max=500"`
	Date        string `json:"date" binding:"required,datetime=2006-01-02T15:04:05Z07:00"`
	Location    string `json:"location" binding:"required,min=3,max=200"`
}

func (m *EventModel) Insert(event *Event) error {
	// Create a context with a 3‑second timeout. If the DB operation hangs longer
	// than this, the context is cancelled and the query is aborted. We ALWAYS
	// call the cancel function to release the timer resources; `defer cancel()`
	// guarantees it runs when this Insert method returns (success OR error).
	cts, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	// IMPORTANT: When you want to read back the auto-generated ID in one round trip
	// you need a RETURNING (PostgreSQL or recent SQLite builds) clause so that the
	// driver actually returns a row containing that ID. Without RETURNING, calling
	// Scan will give: "sql: no rows in result set".
	//
	// Placeholder styles:
	//   PostgreSQL: $1, $2, ... (as below)
	//   SQLite/MySQL: use ?, ?, ... instead (change the query accordingly)
	// If you are using SQLite and it DOES NOT support RETURNING, you must instead:
	//   res, err := m.DB.ExecContext(cts, insertWithoutReturning, ...)
	//   id, err := res.LastInsertId()
	// and assign event.ID = int(id).

	query := `INSERT INTO events (owner_id, title, description, date, location)
		  VALUES ($1, $2, $3, $4, $5) RETURNING id`

	// QueryRowContext sends the statement to the DB immediately. Any error is
	// stored inside the returned *Row and surfaced ONLY when we call Scan.
	// Scan reads the single returned row, placing the first (and only) column
	// into &event.ID.
	return m.DB.QueryRowContext(cts, query,
		event.OwnerID,
		event.Title,
		event.Description,
		event.Date,
		event.Location,
	).Scan(&event.ID)
}

// ListEvents returns all events (optionally filtered by owner ID if > 0).
// NOTE on return type: we return []Event, not *([]Event).
// A slice header already contains a pointer to its underlying array plus length & capacity.
// Returning a pointer to a slice almost never adds value and complicates usage.
// Signature pattern: ([]T, error) is idiomatic.
func (m *EventModel) ListEvents() ([]*Event, error) {
	cts, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	// Build query. If ownerID > 0 we filter. Placeholder style here is PostgreSQL ($1)
	// If you switch to SQLite/MySQL, change $1 to ? and adjust parameter order.
	query := `SELECT id, owner_id, title, description, date, location FROM events`

	rows, err := m.DB.QueryContext(cts, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// We store concrete Event values, not pointers. If later you need mutation of
	// individual elements after returning, you can switch to []*Event.
	events := []*Event{}

	for rows.Next() {
		var ev Event
		if err := rows.Scan(&ev.ID, &ev.OwnerID, &ev.Title, &ev.Description, &ev.Date, &ev.Location); err != nil {
			return nil, err
		}
		events = append(events, &ev)
	}
	// Check for iteration errors (e.g. driver/network issues discovered late)
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return events, nil
}

func (m *EventModel) GetByID(id int) (*Event, error) {
	cts, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `SELECT id, owner_id, title, description, date, location FROM events WHERE id = $1`

	var ev Event
	err := m.DB.QueryRowContext(cts, query, id).Scan(
		&ev.ID,
		&ev.OwnerID,
		&ev.Title,
		&ev.Description,
		&ev.Date,
		&ev.Location,
	)
	// if err != nil {
	// 	if err == sql.ErrNoRows {
	// 		return nil, nil // No event found with the given ID
	// 	}
	// 	return nil, err
	// }

	return &ev, err
}

func (m *EventModel) DeleteByID(id int) error {
	cts, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `DELETE FROM events WHERE id = $1`

	res, err := m.DB.ExecContext(cts, query, id)
	if err != nil {
		return err
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (m *EventModel) Update(event *Event) error {
	cts, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	query := `UPDATE events SET owner_id = $1, title = $2, description = $3, date = $4, location = $5 WHERE id = $6`

	_, err := m.DB.ExecContext(cts, query,
		event.OwnerID,
		event.Title,
		event.Description,
		event.Date,
		event.Location,
		event.ID,
	)
	return err
}
