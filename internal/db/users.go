package db

import (
	"strings"

	"github.com/jmoiron/sqlx"

	"github.com/Oskarovsky/lekoteka/internal/models"
)

func CreateUser(d *sqlx.DB, email, passwordHash, name string) (int64, error) {
	res, err := d.Exec(
		`INSERT INTO users (email, password_hash, name) VALUES (?, ?, ?)`,
		strings.ToLower(strings.TrimSpace(email)), passwordHash, strings.TrimSpace(name))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func GetUserByEmail(d *sqlx.DB, email string) (*models.User, error) {
	var u models.User
	err := d.Get(&u, `SELECT * FROM users WHERE email = ?`, strings.ToLower(strings.TrimSpace(email)))
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func GetUser(d *sqlx.DB, id int64) (*models.User, error) {
	var u models.User
	err := d.Get(&u, `SELECT * FROM users WHERE id = ?`, id)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func CountUsers(d *sqlx.DB) int {
	var n int
	_ = d.Get(&n, `SELECT COUNT(*) FROM users`)
	return n
}
