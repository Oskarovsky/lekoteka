// Package push wysyła Web Push (VAPID). Prod bez IPv6 — transport IPv4 ustawia main.
package push

import (
	"encoding/json"
	"net/http"

	webpush "github.com/SherClockHolmes/webpush-go"
	"github.com/jmoiron/sqlx"

	"github.com/Oskarovsky/lekoteka/internal/db"
)

type Service struct {
	d          *sqlx.DB
	pub, priv  string
	subscriber string
}

func New(d *sqlx.DB, vapidPublic, vapidPrivate, subject string) *Service {
	return &Service{d: d, pub: vapidPublic, priv: vapidPrivate, subscriber: subject}
}

func (s *Service) Available() bool { return s != nil && s.pub != "" && s.priv != "" }

type payload struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	URL   string `json:"url"`
	Tag   string `json:"tag"`
}

// SendToUser wysyła powiadomienie do wszystkich urządzeń użytkownika. Tag pozwala
// nadpisać poprzednie przypomnienie o tej samej dawce (zamiast mnożyć bąbelki).
func (s *Service) SendToUser(userID int64, title, body, url, tag string) (sent, failed int) {
	if !s.Available() {
		return 0, 0
	}
	subs, err := db.ListPushForUser(s.d, userID)
	if err != nil {
		return 0, 0
	}
	if url == "" {
		url = "https://lekoteka.slyk.pl/"
	}
	msg, _ := json.Marshal(payload{Title: title, Body: body, URL: url, Tag: tag})
	for _, sub := range subs {
		resp, e := webpush.SendNotification(msg, &webpush.Subscription{
			Endpoint: sub.Endpoint,
			Keys:     webpush.Keys{P256dh: sub.P256dh, Auth: sub.Auth},
		}, &webpush.Options{
			Subscriber: s.subscriber, VAPIDPublicKey: s.pub, VAPIDPrivateKey: s.priv, TTL: 3600,
		})
		if e != nil {
			failed++
			continue
		}
		code := resp.StatusCode
		resp.Body.Close()
		if code == http.StatusGone || code == http.StatusNotFound {
			_ = db.DeletePush(s.d, sub.Endpoint)
		}
		if code >= 200 && code < 300 {
			sent++
		} else {
			failed++
		}
	}
	return sent, failed
}
