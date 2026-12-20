// Lekoteka — organizer leczenia rodziny: leki, dawki do odhaczania i przypomnienia push.
package main

import (
	"context"
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"

	"github.com/Oskarovsky/lekoteka/internal/auth"
	"github.com/Oskarovsky/lekoteka/internal/config"
	"github.com/Oskarovsky/lekoteka/internal/db"
	"github.com/Oskarovsky/lekoteka/internal/push"
	"github.com/Oskarovsky/lekoteka/internal/reminder"
	"github.com/Oskarovsky/lekoteka/internal/web"
)

//go:embed all:web
var webFS embed.FS

func main() {
	// Generator kluczy VAPID: `lekoteka genvapid` → linie do pliku env.
	if len(os.Args) > 1 && os.Args[1] == "genvapid" {
		priv, pub, err := webpush.GenerateVAPIDKeys()
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("LEKOTEKA_VAPID_PUBLIC=%s\nLEKOTEKA_VAPID_PRIVATE=%s\n", pub, priv)
		return
	}

	cfg := config.Load()
	forceIPv4() // prod bez IPv6 (push do zewn. serwerów)

	if dir := filepath.Dir(cfg.DBPath); dir != "" {
		_ = os.MkdirAll(dir, 0o755)
	}
	database, err := db.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("baza (%s): %v", cfg.DBPath, err)
	}
	defer database.Close()

	tmpl := template.Must(template.New("").Funcs(funcMap()).ParseFS(webFS, "web/templates/*.html"))
	staticFS, err := fs.Sub(webFS, "web/static")
	if err != nil {
		log.Fatal(err)
	}

	am := auth.NewManager(cfg.SessionSecret, cfg.SecureCookie)
	pusher := push.New(database, cfg.VAPIDPublic, cfg.VAPIDPrivate, cfg.VAPIDSubject)
	srv := web.New(cfg, database, am, pusher, tmpl, staticFS)

	go reminder.New(database, cfg, pusher).Run()

	log.Printf("Lekoteka na %s (push=%v, reminder co %dmin, stop po %dh, cisza %d-%d)",
		cfg.Addr, pusher.Available(), cfg.ReminderEvery, cfg.ReminderStop, cfg.QuietFrom, cfg.QuietTo)
	server := &http.Server{Addr: cfg.Addr, Handler: srv.Routes(), ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(server.ListenAndServe())
}

func forceIPv4() {
	d := &net.Dialer{Timeout: 10 * time.Second}
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		if network == "tcp" || network == "tcp6" {
			network = "tcp4"
		}
		return d.DialContext(ctx, network, addr)
	}
	http.DefaultTransport = tr
}

func funcMap() template.FuncMap {
	return template.FuncMap{
		"pct": func(a, b int) int {
			if b == 0 {
				return 0
			}
			return a * 100 / b
		},
	}
}
