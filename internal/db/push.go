package db

import (
	"github.com/jmoiron/sqlx"

	"github.com/Oskarovsky/lekoteka/internal/models"
)

func SavePush(d *sqlx.DB, userID int64, endpoint, p256dh, auth string) error {
	_, err := d.Exec(`
		INSERT INTO push_subscriptions (user_id, endpoint, p256dh, auth) VALUES (?, ?, ?, ?)
		ON CONFLICT(endpoint) DO UPDATE SET user_id=excluded.user_id, p256dh=excluded.p256dh, auth=excluded.auth`,
		userID, endpoint, p256dh, auth)
	return err
}

func ListPushForUser(d *sqlx.DB, userID int64) ([]models.PushSub, error) {
	var subs []models.PushSub
	err := d.Select(&subs, `SELECT id, user_id, endpoint, p256dh, auth FROM push_subscriptions WHERE user_id = ?`, userID)
	return subs, err
}

func DeletePush(d *sqlx.DB, endpoint string) error {
	_, err := d.Exec(`DELETE FROM push_subscriptions WHERE endpoint = ?`, endpoint)
	return err
}
