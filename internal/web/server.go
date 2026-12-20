package web

import (
	"fmt"
	"html/template"
	"io/fs"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jmoiron/sqlx"

	"github.com/Oskarovsky/lekoteka/internal/auth"
	"github.com/Oskarovsky/lekoteka/internal/config"
	"github.com/Oskarovsky/lekoteka/internal/push"
)

type Server struct {
	cfg    config.Config
	d      *sqlx.DB
	auth   *auth.Manager
	push   *push.Service
	tmpl   *template.Template
	static fs.FS
}

func New(cfg config.Config, d *sqlx.DB, am *auth.Manager, p *push.Service, tmpl *template.Template, static fs.FS) *Server {
	return &Server{cfg: cfg, d: d, auth: am, push: p, tmpl: tmpl, static: static}
}

func (s *Server) Routes() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(middleware.RealIP)

	r.Get("/login", s.loginPage)
	r.Post("/login", s.doLogin)
	r.Get("/register", s.registerPage)
	r.Post("/register", s.doRegister)
	r.Post("/logout", s.doLogout)
	r.Get("/manifest.json", s.manifest)
	r.Get("/sw.js", s.serviceWorker)
	r.Get("/push/pubkey", s.pushPubKey)
	r.Handle("/static/*", http.StripPrefix("/static/", http.FileServer(http.FS(s.static))))

	r.Group(func(r chi.Router) {
		r.Use(s.requireAuth)
		r.Get("/", s.today)
		r.Post("/doses/{id}/taken", s.doseTaken)
		r.Post("/doses/{id}/undo", s.doseUndo)
		r.Post("/doses/{id}/skip", s.doseSkip)
		r.Get("/meds", s.medsPage)
		r.Get("/meds/new", s.medNewPage)
		r.Post("/meds", s.medCreate)
		r.Post("/meds/{id}/active", s.medToggleActive)
		r.Post("/meds/{id}/delete", s.medDelete)
		r.Get("/family", s.familyPage)
		r.Post("/family", s.familyCreate)
		r.Post("/family/{id}/delete", s.familyDelete)
		r.Get("/settings", s.settingsPage)
		r.Post("/push/subscribe", s.pushSubscribe)
		r.Post("/push/test", s.pushTest)
	})
	return r
}

func (s *Server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.auth.UserID(r) == 0 {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if r.Method == http.MethodPost && !s.auth.CheckCSRF(r) {
			http.Error(w, "zły token CSRF — odśwież stronę", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type page struct {
	Title       string
	Nav         string
	CSRF        string
	VAPIDPublic string
	Flash       string
	Error       string
	Data        any
}

func (s *Server) render(w http.ResponseWriter, name, title, nav string, data any) {
	p := page{Title: title, Nav: nav, CSRF: s.auth.CSRFToken(), VAPIDPublic: s.cfg.VAPIDPublic, Data: data}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.tmpl.ExecuteTemplate(w, name, p); err != nil {
		http.Error(w, fmt.Sprintf("template: %v", err), http.StatusInternalServerError)
	}
}

func (s *Server) renderPage(w http.ResponseWriter, p page, name string) {
	if p.CSRF == "" {
		p.CSRF = s.auth.CSRFToken()
	}
	p.VAPIDPublic = s.cfg.VAPIDPublic
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.tmpl.ExecuteTemplate(w, name, p); err != nil {
		http.Error(w, fmt.Sprintf("template: %v", err), http.StatusInternalServerError)
	}
}
