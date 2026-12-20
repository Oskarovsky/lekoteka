package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Addr          string
	DBPath        string
	SessionSecret string
	SecureCookie  bool
	VAPIDPublic   string
	VAPIDPrivate  string
	VAPIDSubject  string
	ReminderEvery int // co ile minut ponawiać przypomnienie o niewziętej dawce
	ReminderStop  int // po ilu godzinach od terminu przestać i oznaczyć 'missed'
	QuietFrom     int // godzina początku ciszy nocnej (np. 22)
	QuietTo       int // godzina końca ciszy nocnej (np. 7)
}

func env(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

func atoi(s string, def int) int {
	if n, err := strconv.Atoi(strings.TrimSpace(s)); err == nil {
		return n
	}
	return def
}

func Load() Config {
	return Config{
		Addr:          env("ADDR", "127.0.0.1:8092"),
		DBPath:        env("LEKOTEKA_DB", "./data/lekoteka.db"),
		SessionSecret: env("LEKOTEKA_SESSION_SECRET", "dev-insecure-change-me"),
		SecureCookie:  env("LEKOTEKA_SECURE_COOKIE", "1") != "0",
		VAPIDPublic:   env("LEKOTEKA_VAPID_PUBLIC", ""),
		VAPIDPrivate:  env("LEKOTEKA_VAPID_PRIVATE", ""),
		VAPIDSubject:  env("LEKOTEKA_VAPID_SUBJECT", "mailto:admin@slyk.pl"),
		ReminderEvery: atoi(env("LEKOTEKA_REMIND_EVERY_MIN", ""), 30),
		ReminderStop:  atoi(env("LEKOTEKA_REMIND_STOP_H", ""), 3),
		QuietFrom:     atoi(env("LEKOTEKA_QUIET_FROM", ""), 22),
		QuietTo:       atoi(env("LEKOTEKA_QUIET_TO", ""), 7),
	}
}
