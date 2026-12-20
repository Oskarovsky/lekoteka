package db

import (
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/Oskarovsky/lekoteka/internal/models"
)

// GenerateDosesForWindow tworzy dawki na dziś..+days z aktywnych leków i ich pór.
// INSERT OR IGNORE (unikat medication_id+due_at) — bezpieczne przy powtórzeniach.
func GenerateDosesForWindow(d *sqlx.DB, days int) error {
	meds, err := ActiveMeds(d)
	if err != nil {
		return err
	}
	now := time.Now()
	for _, m := range meds {
		times, _ := MedTimes(d, m.ID)
		if len(times) == 0 {
			continue
		}
		for off := 0; off <= days; off++ {
			day := now.AddDate(0, 0, off)
			date := day.Format("2006-01-02")
			if m.EndDate != "" && date > m.EndDate {
				continue
			}
			for _, t := range times {
				due := date + " " + t
				_, err := d.Exec(
					`INSERT OR IGNORE INTO doses (medication_id, member_id, due_at) VALUES (?, ?, ?)`,
					m.ID, m.MemberID, due)
				if err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// DosesForDay zwraca dawki użytkownika dla danej daty (z nazwą leku i profilu).
func DosesForDay(d *sqlx.DB, userID int64, date string) ([]models.Dose, error) {
	var doses []models.Dose
	err := d.Select(&doses, `
		SELECT ds.*, m.name AS med_name, m.dosage AS dosage, fm.name AS member_name
		FROM doses ds
		JOIN medications m ON m.id = ds.medication_id
		JOIN family_members fm ON fm.id = ds.member_id
		WHERE fm.user_id = ? AND substr(ds.due_at,1,10) = ?
		ORDER BY ds.due_at ASC, fm.name ASC`, userID, date)
	return doses, err
}

// MarkDose ustawia status dawki (taken/skipped/pending) z pilnowaniem własności.
func MarkDose(d *sqlx.DB, userID, doseID int64, status string) error {
	taken := "NULL"
	if status == "taken" {
		taken = "datetime('now','localtime')"
	}
	_, err := d.Exec(`
		UPDATE doses SET status = ?, taken_at = `+taken+`
		WHERE id = ? AND member_id IN (SELECT id FROM family_members WHERE user_id = ?)`,
		status, doseID, userID)
	return err
}

// ReminderDue to zaległa, nieodhaczona dawka wraz z właścicielem (do push).
type ReminderDue struct {
	DoseID         int64          `db:"dose_id"`
	UserID         int64          `db:"user_id"`
	MedName        string         `db:"med_name"`
	Dosage         string         `db:"dosage"`
	MemberName     string         `db:"member_name"`
	DueAt          string         `db:"due_at"`
	LastRemindedAt string         `db:"last_reminded_at"`
	ReminderCount  int            `db:"reminder_count"`
}

// PendingDue zwraca wszystkie dawki pending z terminem <= teraz (silnik decyduje
// o interwale, oknie i ciszy nocnej).
func PendingDue(d *sqlx.DB, now time.Time) ([]ReminderDue, error) {
	var rows []ReminderDue
	err := d.Select(&rows, `
		SELECT ds.id AS dose_id, fm.user_id AS user_id, m.name AS med_name, m.dosage AS dosage,
		       fm.name AS member_name, ds.due_at AS due_at,
		       COALESCE(ds.last_reminded_at,'') AS last_reminded_at, ds.reminder_count AS reminder_count
		FROM doses ds
		JOIN medications m ON m.id = ds.medication_id
		JOIN family_members fm ON fm.id = ds.member_id
		WHERE ds.status = 'pending' AND ds.due_at <= ?`,
		now.Format("2006-01-02 15:04"))
	return rows, err
}

func TouchReminder(d *sqlx.DB, doseID int64) error {
	_, err := d.Exec(
		`UPDATE doses SET last_reminded_at = datetime('now','localtime'), reminder_count = reminder_count + 1 WHERE id = ?`,
		doseID)
	return err
}

func MarkMissed(d *sqlx.DB, doseID int64) error {
	_, err := d.Exec(`UPDATE doses SET status = 'missed' WHERE id = ? AND status = 'pending'`, doseID)
	return err
}

// Adherence liczy wzięte vs wszystkie (nie-pending) dawki za ostatnie n dni.
func Adherence(d *sqlx.DB, userID int64, days int) (taken, total int) {
	since := time.Now().AddDate(0, 0, -days).Format("2006-01-02")
	_ = d.Get(&total, `
		SELECT COUNT(*) FROM doses ds JOIN family_members fm ON fm.id=ds.member_id
		WHERE fm.user_id=? AND substr(ds.due_at,1,10) >= ? AND ds.status IN ('taken','missed','skipped')`, userID, since)
	_ = d.Get(&taken, `
		SELECT COUNT(*) FROM doses ds JOIN family_members fm ON fm.id=ds.member_id
		WHERE fm.user_id=? AND substr(ds.due_at,1,10) >= ? AND ds.status='taken'`, userID, since)
	return
}
