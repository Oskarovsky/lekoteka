// Package reminder to silnik przypomnień o lekach: generuje dawki na najbliższe
// dni i cyklicznie ponawia powiadomienia o zaległych, nieodhaczonych dawkach,
// aż user oznaczy „wzięte" (albo minie okno — wtedy 'missed'). Szanuje ciszę nocną.
package reminder

import (
	"fmt"
	"log"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/Oskarovsky/lekoteka/internal/config"
	"github.com/Oskarovsky/lekoteka/internal/db"
	"github.com/Oskarovsky/lekoteka/internal/push"
)

type Engine struct {
	d    *sqlx.DB
	cfg  config.Config
	push *push.Service
}

func New(d *sqlx.DB, cfg config.Config, p *push.Service) *Engine {
	return &Engine{d: d, cfg: cfg, push: p}
}

// Run startuje pętlę: natychmiast, potem co minutę.
func (e *Engine) Run() {
	e.tick()
	t := time.NewTicker(1 * time.Minute)
	for range t.C {
		e.tick()
	}
}

func (e *Engine) tick() {
	// Dawki na dziś i jutro muszą istnieć, zanim je przypomnimy.
	if err := db.GenerateDosesForWindow(e.d, 1); err != nil {
		log.Printf("reminder: generowanie dawek: %v", err)
	}
	now := time.Now()
	due, err := db.PendingDue(e.d, now)
	if err != nil {
		log.Printf("reminder: pobranie zaległych: %v", err)
		return
	}
	window := time.Duration(e.cfg.ReminderStop) * time.Hour
	interval := time.Duration(e.cfg.ReminderEvery) * time.Minute
	quiet := e.inQuietHours(now)

	for _, r := range due {
		dueAt, err := time.ParseInLocation("2006-01-02 15:04", r.DueAt, now.Location())
		if err != nil {
			continue
		}
		// Po oknie → oznacz 'missed' i nie przypominaj dalej.
		if now.Sub(dueAt) > window {
			_ = db.MarkMissed(e.d, r.DoseID)
			continue
		}
		if quiet {
			continue
		}
		// Ponów tylko jeśli minął interwał od ostatniego przypomnienia.
		if r.LastRemindedAt != "" {
			if last, err := time.ParseInLocation("2006-01-02 15:04:05", r.LastRemindedAt, now.Location()); err == nil {
				if now.Sub(last) < interval {
					continue
				}
			}
		}
		e.remind(r)
	}
}

func (e *Engine) remind(r db.ReminderDue) {
	title := "Czas na lek 💊"
	body := fmt.Sprintf("%s (%s) dla: %s — oznacz jako wzięte", r.MedName, r.Dosage, r.MemberName)
	if r.Dosage == "" {
		body = fmt.Sprintf("%s dla: %s — oznacz jako wzięte", r.MedName, r.MemberName)
	}
	if r.ReminderCount > 0 {
		title = "Przypomnienie: lek 💊"
	}
	tag := fmt.Sprintf("dose-%d", r.DoseID)
	if e.push != nil {
		e.push.SendToUser(r.UserID, title, body, "https://lekoteka.slyk.pl/", tag)
	}
	_ = db.TouchReminder(e.d, r.DoseID)
}

// inQuietHours obsługuje też zakres przez północ (np. 22→7).
func (e *Engine) inQuietHours(now time.Time) bool {
	h := now.Hour()
	from, to := e.cfg.QuietFrom, e.cfg.QuietTo
	if from == to {
		return false
	}
	if from < to {
		return h >= from && h < to
	}
	return h >= from || h < to
}
