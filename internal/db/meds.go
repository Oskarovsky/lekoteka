package db

import (
	"strings"

	"github.com/jmoiron/sqlx"

	"github.com/Oskarovsky/lekoteka/internal/models"
)

// CreateMedication tworzy lek wraz z porami przyjmowania (times = ["08:00","20:00"]).
func CreateMedication(d *sqlx.DB, memberID int64, name, dosage, notes, endDate string, times []string) (int64, error) {
	tx, err := d.Beginx()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	var end interface{}
	if strings.TrimSpace(endDate) != "" {
		end = endDate
	}
	res, err := tx.Exec(
		`INSERT INTO medications (member_id, name, dosage, notes, end_date) VALUES (?, ?, ?, ?, ?)`,
		memberID, strings.TrimSpace(name), strings.TrimSpace(dosage), strings.TrimSpace(notes), end)
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	for _, t := range times {
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}
		if _, err := tx.Exec(`INSERT INTO med_times (medication_id, time_of_day) VALUES (?, ?)`, id, t); err != nil {
			return 0, err
		}
	}
	return id, tx.Commit()
}

// ListMedications zwraca leki użytkownika (wszystkie profile) z nazwą profilu i porami.
func ListMedications(d *sqlx.DB, userID int64) ([]models.Medication, error) {
	var meds []models.Medication
	err := d.Select(&meds, `
		SELECT m.*, fm.name AS member_name
		FROM medications m
		JOIN family_members fm ON fm.id = m.member_id
		WHERE fm.user_id = ?
		ORDER BY m.active DESC, m.id DESC`, userID)
	if err != nil {
		return nil, err
	}
	for i := range meds {
		var times []string
		_ = d.Select(&times, `SELECT time_of_day FROM med_times WHERE medication_id = ? ORDER BY time_of_day`, meds[i].ID)
		meds[i].Times = times
	}
	return meds, nil
}

// MedTimes zwraca pory leku.
func MedTimes(d *sqlx.DB, medID int64) ([]string, error) {
	var times []string
	err := d.Select(&times, `SELECT time_of_day FROM med_times WHERE medication_id = ? ORDER BY time_of_day`, medID)
	return times, err
}

// GetMedicationOwned sprawdza, że lek należy do użytkownika.
func GetMedicationOwned(d *sqlx.DB, userID, medID int64) (*models.Medication, error) {
	var m models.Medication
	err := d.Get(&m, `
		SELECT m.*, fm.name AS member_name
		FROM medications m JOIN family_members fm ON fm.id = m.member_id
		WHERE m.id = ? AND fm.user_id = ?`, medID, userID)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func SetMedActive(d *sqlx.DB, userID, medID int64, active bool) error {
	a := 0
	if active {
		a = 1
	}
	_, err := d.Exec(`
		UPDATE medications SET active = ?
		WHERE id = ? AND member_id IN (SELECT id FROM family_members WHERE user_id = ?)`,
		a, medID, userID)
	return err
}

func DeleteMedication(d *sqlx.DB, userID, medID int64) error {
	_, err := d.Exec(`
		DELETE FROM medications
		WHERE id = ? AND member_id IN (SELECT id FROM family_members WHERE user_id = ?)`,
		medID, userID)
	return err
}

// ActiveMedsForDoseGen zwraca aktywne leki + ich pory (do generowania dawek).
type ActiveMed struct {
	ID       int64  `db:"id"`
	MemberID int64  `db:"member_id"`
	EndDate  string `db:"end_date"`
}

func ActiveMeds(d *sqlx.DB) ([]ActiveMed, error) {
	var ms []ActiveMed
	err := d.Select(&ms, `SELECT id, member_id, COALESCE(end_date,'') AS end_date FROM medications WHERE active = 1`)
	return ms, err
}
