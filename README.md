# Lekoteka

**Organizer leczenia rodziny** — wyniki badań, wizyty, leki i dokumenty w jednym miejscu (bez udawania lekarza).

Pinezka / init repo. Produkt właściwy: katalog wyników dzieci, planowane wizyty, historia leków, zdjęcia i skany „od ręki”.

## Plan MVP

- Profile członków rodziny (rodzic / dziecko)
- Wyniki: upload zdjęcia / PDF / skan
- Wizyty: termin, lekarz, co zabrać
- Leki: nazwa, dawkowanie, okres przyjmowania
- Współdzielony dostęp rodziców

## Status

Init only — implementacja po walidacji kierunku JDG cashflow.

```bash
go run ./cmd/lekoteka
# http://127.0.0.1:8092
```

## Deploy

DNS: `lekoteka.slyk.pl` **A** → `91.205.75.145`

```bash
./deploy/deploy-to-vps.sh
```

Port produkcyjny: `127.0.0.1:8092` (8090 zajęte przez dashboard.slyk.pl).
