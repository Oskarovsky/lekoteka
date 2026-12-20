# Lekoteka — zasady projektu

Wspólne zasady: `~/Developer/CLAUDE.md`. **Lekoteka** — organizer leczenia rodziny
(wyniki, wizyty, leki, skany/zdjęcia w jednym miejscu; NIE udaje lekarza).
Repo prywatne: github.com/Oskarovsky/lekoteka, gałąź główna **`master`**.

## Status (aktualny)
**Pinezka / landing** — wdrożona i żywa na **https://lekoteka.slyk.pl** (HTTPS, http→https).
To placeholder: jeden plik serwuje stronę „wkrótce". Pełne MVP dopiero po walidacji
kierunku (JDG cashflow). Nie ma jeszcze bazy, kont, uploadu — to następny etap.

## Stack
- Go, biblioteka standardowa `net/http` (bez zależności zewnętrznych), moduł
  `github.com/Oskarovsky/lekoteka`, go 1.22.
- Całość to na razie `cmd/lekoteka/main.go` — serwuje stronę HTML inline.
- Port: **127.0.0.1:8092** (8081 = gowhere, 8090 = dashboard.slyk.pl, 8092 = lekoteka).

## Komendy
- Lokalnie: `go run ./cmd/lekoteka` → http://127.0.0.1:8092 (ADDR nadpisuje port).
- Build na serwer: `GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bin/lekoteka-linux ./cmd/lekoteka`.

## Cykl pracy i wdrożenie
commit → gałąź → PR → scalenie do `master` → wdrożenie z `master`.
Wdrożenie jedną komendą (build + upload + systemd + nginx + certbot):
```bash
./deploy/deploy-to-vps.sh
```
Jeśli auto-mode zablokuje akcje na serwerze, podaj użytkownikowi komendę z prefiksem `!`.

## Serwer
Wspólny VPS slyk: 91.205.75.145 (`ssh -i ~/.ssh/id_ed25519 root@91.205.75.145`).
- Usługa `lekoteka.service` (User=lekoteka), katalog `/opt/lekoteka` (binarka `lekoteka`
  + `lekoteka.env` z `ADDR=127.0.0.1:8092`).
- nginx: `nginx-lekoteka.slyk.pl` (sites-enabled), proxy → 127.0.0.1:8092, TLS Let's Encrypt.
- DNS: `lekoteka.slyk.pl` A → 91.205.75.145.

## Plan MVP (do zrobienia)
- Profile członków rodziny (rodzic / dziecko), współdzielony dostęp rodziców.
- Wyniki badań: upload zdjęcia / PDF / skan.
- Wizyty: termin, lekarz, „co zabrać".
- Leki: nazwa, dawkowanie, okres przyjmowania.
- Zastrzeżenie produktowe: narzędzie organizacyjne, nie porada medyczna.
