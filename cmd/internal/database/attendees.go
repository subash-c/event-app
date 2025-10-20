package database

import (
	"context"
	"database/sql"
	"log"
	"time"
)

type AttendeeModel struct {
	DB *sql.DB
}

type Attendee struct {
	ID      int `json:"id"`
	UserID  int `json:"userId" binding:"required"`
	EventID int `json:"eventId" binding:"required"`
}

func (m *AttendeeModel) AddAttendeeToEvent(attendee *Attendee) (*Attendee, error) {
	ctx , cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	query := `INSERT INTO attendees (user_id, event_id) VALUES ($1, $2) RETURNING id`

	err := m.DB.QueryRowContext(ctx, query, attendee.UserID, attendee.EventID).Scan(&attendee.ID)
	if err != nil {
		return nil, err
	}
	return attendee, nil
}

func (m *AttendeeModel) VerifyUserIsInAttendees(userID, eventID int) (bool, error) {
	ctx , cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	query := `SELECT id FROM attendees WHERE user_id = $1 AND event_id = $2`

	row := m.DB.QueryRowContext(ctx, query, userID, eventID)
	var id int
	err := row.Scan(&id)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (m *AttendeeModel) GetAttendeesFromEvent(eventID int) ([]*User, error) {
	ctx , cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	query := `SELECT u.id, u.name, u.email
			 FROM users u
			 JOIN attendees a ON u.id = a.user_id
			 WHERE a.event_id = $1`
 
	rows, err := m.DB.QueryContext(ctx, query, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*User

	for rows.Next() {
		var u User
		err := rows.Scan(&u.ID, &u.Name, &u.Email)
		if err != nil {
			return nil, err
		}
		users = append(users, &u)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	log.Printf("Retrieved %d attendees for event ID %d", len(users), eventID)

	return users, nil
}

func (m *AttendeeModel) Remove(eventID, userID int) (bool, error) {
	ctx , cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	query := `DELETE FROM attendees WHERE event_id = $1 AND user_id = $2`

	res, err := m.DB.ExecContext(ctx, query, eventID, userID)
	if err != nil {
		return false, err
	}

	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	if n == 0 {
		return false, nil
	}

	return true, nil
}

func (m *AttendeeModel) GetEventsByUserID(userID int) ([]*Event, error) {
	ctx , cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	query := `SELECT e.id, e.owner_id, e.title, e.description, e.date, e.location
			 FROM events e
			 JOIN attendees a ON e.id = a.event_id
			 WHERE a.user_id = $1`
 
	rows, err := m.DB.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*Event

	for rows.Next() {
		var ev Event
		err := rows.Scan(&ev.ID, &ev.OwnerID, &ev.Title, &ev.Description, &ev.Date, &ev.Location)
		if err != nil {
			return nil, err
		}
		events = append(events, &ev)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return events, nil
}