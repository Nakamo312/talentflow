package models

import "database/sql"

type User struct {
	ID       int
	Username string
	Password string
	IsAdmin  bool
}

func GetUserByUsername(db *sql.DB, username string) (*User, error) {
	u := &User{}
	err := db.QueryRow(
		`SELECT id, username, password, is_admin FROM users WHERE username = $1`,
		username,
	).Scan(&u.ID, &u.Username, &u.Password, &u.IsAdmin)
	if err != nil {
		return nil, err
	}
	return u, nil
}
