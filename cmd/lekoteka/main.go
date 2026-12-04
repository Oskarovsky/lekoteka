package main

import (
	"fmt"
	"net/http"
	"os"
)

// Pinezka: organizer leczenia rodziny (wyniki, wizyty, leki, skany).
// Pełne MVP po JDG cashflow.
func main() {
	addr := getenv("ADDR", ":8090")
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><meta charset=utf-8>
<title>Lekoteka</title>
<body style="font-family:system-ui;max-width:40rem;margin:10vh auto;padding:0 1rem">
<h1>Lekoteka</h1>
<p>Organizer leczenia rodziny — pinezka repo. Wkrótce: wyniki, wizyty, leki, zdjęcia/skany.</p>
<p><a href="https://github.com/Oskarovsky/lekoteka">github.com/Oskarovsky/lekoteka</a></p>
</body>`)
	})
	fmt.Println("Lekoteka pin → http://127.0.0.1" + addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		panic(err)
	}
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
