package models

import (
	"database/sql"
	"time"
)

type User struct {
	ID           int64  `db:"id"`
	Email        string `db:"email"`
	PasswordHash string `db:"password_hash"`
	Name         string `db:"name"`
	CreatedAt    string `db:"created_at"`
}

type FamilyMember struct {
	ID        int64  `db:"id"`
	UserID    int64  `db:"user_id"`
	Name      string `db:"name"`
	Relation  string `db:"relation"`
	CreatedAt string `db:"created_at"`
}

func (m FamilyMember) RelationLabel() string {
	switch m.Relation {
	case "self":
		return "Ja"
	case "child":
		return "Dziecko"
	default:
		return "Inny"
	}
}

type Medication struct {
	ID        int64          `db:"id"`
	MemberID  int64          `db:"member_id"`
	Name      string         `db:"name"`
	Dosage    string         `db:"dosage"`
	Notes     string         `db:"notes"`
	Active    int            `db:"active"`
	StartDate string         `db:"start_date"`
	EndDate   sql.NullString `db:"end_date"`
	CreatedAt string         `db:"created_at"`
	// Dołączane w zapytaniach (nie z kolumn):
	Times      []string `db:"-"`
	MemberName string   `db:"member_name"`
}

type MedTime struct {
	ID           int64  `db:"id"`
	MedicationID int64  `db:"medication_id"`
	TimeOfDay    string `db:"time_of_day"`
}

// Dose to konkretna dawka do odhaczenia.
type Dose struct {
	ID             int64          `db:"id"`
	MedicationID   int64          `db:"medication_id"`
	MemberID       int64          `db:"member_id"`
	DueAt          string         `db:"due_at"`
	Status         string         `db:"status"`
	TakenAt        sql.NullString `db:"taken_at"`
	LastRemindedAt sql.NullString `db:"last_reminded_at"`
	ReminderCount  int            `db:"reminder_count"`
	CreatedAt      string         `db:"created_at"`
	// Dołączane:
	MedName    string `db:"med_name"`
	Dosage     string `db:"dosage"`
	MemberName string `db:"member_name"`
}

// TimeLabel zwraca samą godzinę "HH:MM" z due_at.
func (d Dose) TimeLabel() string {
	if len(d.DueAt) >= 16 {
		return d.DueAt[11:16]
	}
	return d.DueAt
}

func (d Dose) IsTaken() bool { return d.Status == "taken" }

// Overdue: termin minął, a dawka nadal nieodhaczona.
func (d Dose) Overdue(now time.Time) bool {
	if d.Status != "pending" {
		return false
	}
	t, err := time.ParseInLocation("2006-01-02 15:04", d.DueAt, now.Location())
	if err != nil {
		return false
	}
	return now.After(t)
}

type PushSub struct {
	ID       int64  `db:"id"`
	UserID   int64  `db:"user_id"`
	Endpoint string `db:"endpoint"`
	P256dh   string `db:"p256dh"`
	Auth     string `db:"auth"`
}
