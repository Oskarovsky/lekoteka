package db

import (
	"strings"

	"github.com/jmoiron/sqlx"

	"github.com/Oskarovsky/lekoteka/internal/models"
)

func CreateMember(d *sqlx.DB, userID int64, name, relation string) (int64, error) {
	if relation != "self" && relation != "child" && relation != "other" {
		relation = "other"
	}
	res, err := d.Exec(
		`INSERT INTO family_members (user_id, name, relation) VALUES (?, ?, ?)`,
		userID, strings.TrimSpace(name), relation)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func ListMembers(d *sqlx.DB, userID int64) ([]models.FamilyMember, error) {
	var ms []models.FamilyMember
	err := d.Select(&ms, `SELECT * FROM family_members WHERE user_id = ? ORDER BY id ASC`, userID)
	return ms, err
}

// GetMember pilnuje własności (profil musi należeć do użytkownika).
func GetMember(d *sqlx.DB, userID, id int64) (*models.FamilyMember, error) {
	var m models.FamilyMember
	err := d.Get(&m, `SELECT * FROM family_members WHERE id = ? AND user_id = ?`, id, userID)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func DeleteMember(d *sqlx.DB, userID, id int64) error {
	_, err := d.Exec(`DELETE FROM family_members WHERE id = ? AND user_id = ?`, id, userID)
	return err
}
