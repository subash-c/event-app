package database

import (
	"database/sql"
	"fmt"
)

type UserModel struct {
	DB *sql.DB
}

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Password string `json:"-"`
}

func (m *UserModel) CreateUser(user *User) error {
	query := `INSERT INTO users (name, email, password) VALUES ($1, $2, $3) RETURNING id`

	return m.DB.QueryRow(query, user.Name, user.Email, user.Password).Scan(&user.ID)
}

func (m *UserModel) GetUserByID(id int) (*User, error) {
	query := `SELECT id, name, email FROM users WHERE id = $1`

	var u User
	fmt.Println("Executing query:", query, "with id =", id)
	err := m.DB.QueryRow(query, id).Scan(&u.ID, &u.Name, &u.Email)
	// if err != nil {
	// 	if err == sql.ErrNoRows {
	// 		return nil, nil // No user found with the given ID
	// 	}
	// 	return nil, err
	// }

	return &u, err
}

func (m *UserModel) GetUserByEmail(email string) (*User, error) {
	query := `SELECT id, name, email, password FROM users WHERE email = $1`

	var u User
	err := m.DB.QueryRow(query, email).Scan(&u.ID, &u.Name, &u.Email, &u.Password)
	// if err != nil {
	// 	if err == sql.ErrNoRows {
	// 		return nil, nil // No user found with the given email
	// 	}
	// 	return nil, err
	// }

	return &u, err
}