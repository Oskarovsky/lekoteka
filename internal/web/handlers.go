package web

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/Oskarovsky/lekoteka/internal/auth"
	"github.com/Oskarovsky/lekoteka/internal/db"
)

func atoi64(s string) int64 {
	n, _ := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	return n
}

// ---------- Auth ----------

func (s *Server) loginPage(w http.ResponseWriter, r *http.Request) {
	if s.auth.UserID(r) != 0 {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	s.renderPage(w, page{Title: "Logowanie", Error: r.URL.Query().Get("error")}, "login")
}

func (s *Server) doLogin(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	u, err := db.GetUserByEmail(s.d, r.FormValue("email"))
	if err != nil || !auth.CheckPassword(u.PasswordHash, r.FormValue("password")) {
		http.Redirect(w, r, "/login?error=1", http.StatusSeeOther)
		return
	}
	s.auth.Issue(w, u.ID)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) registerPage(w http.ResponseWriter, r *http.Request) {
	if s.auth.UserID(r) != 0 {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	s.renderPage(w, page{Title: "Rejestracja", Error: r.URL.Query().Get("error")}, "register")
}

func (s *Server) doRegister(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	pw := r.FormValue("password")
	name := strings.TrimSpace(r.FormValue("name"))
	if email == "" || len(pw) < 6 {
		http.Redirect(w, r, "/register?error=dane", http.StatusSeeOther)
		return
	}
	if _, err := db.GetUserByEmail(s.d, email); err == nil {
		http.Redirect(w, r, "/register?error=zajęty", http.StatusSeeOther)
		return
	}
	hash, _ := auth.HashPassword(pw)
	uid, err := db.CreateUser(s.d, email, hash, name)
	if err != nil {
		http.Redirect(w, r, "/register?error=dane", http.StatusSeeOther)
		return
	}
	// Domyślny profil „Ja", żeby od razu można było dodać lek.
	self := name
	if self == "" {
		self = "Ja"
	}
	_, _ = db.CreateMember(s.d, uid, self, "self")
	s.auth.Issue(w, uid)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) doLogout(w http.ResponseWriter, r *http.Request) {
	s.auth.Clear(w)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// ---------- Dziś (tracker dawek) ----------

func (s *Server) today(w http.ResponseWriter, r *http.Request) {
	uid := s.auth.UserID(r)
	_ = db.GenerateDosesForWindow(s.d, 1)
	now := time.Now()
	date := now.Format("2006-01-02")
	if q := r.URL.Query().Get("d"); q != "" {
		date = q
	}
	doses, _ := db.DosesForDay(s.d, uid, date)
	members, _ := db.ListMembers(s.d, uid)
	takenN, totalN := db.Adherence(s.d, uid, 7)
	done := 0
	for _, d := range doses {
		if d.IsTaken() {
			done++
		}
	}
	s.render(w, "today", "Dziś", "today", map[string]any{
		"Doses": doses, "Date": date, "IsToday": date == now.Format("2006-01-02"),
		"Now": now.Format("2006-01-02 15:04"), "Members": members,
		"DoneToday": done, "TotalToday": len(doses),
		"AdhTaken": takenN, "AdhTotal": totalN,
	})
}

func (s *Server) doseTaken(w http.ResponseWriter, r *http.Request) {
	_ = db.MarkDose(s.d, s.auth.UserID(r), atoi64(chi.URLParam(r, "id")), "taken")
	s.backToToday(w, r)
}
func (s *Server) doseUndo(w http.ResponseWriter, r *http.Request) {
	_ = db.MarkDose(s.d, s.auth.UserID(r), atoi64(chi.URLParam(r, "id")), "pending")
	s.backToToday(w, r)
}
func (s *Server) doseSkip(w http.ResponseWriter, r *http.Request) {
	_ = db.MarkDose(s.d, s.auth.UserID(r), atoi64(chi.URLParam(r, "id")), "skipped")
	s.backToToday(w, r)
}
func (s *Server) backToToday(w http.ResponseWriter, r *http.Request) {
	dest := "/"
	if d := r.FormValue("d"); d != "" {
		dest = "/?d=" + d
	}
	http.Redirect(w, r, dest, http.StatusSeeOther)
}

// ---------- Leki ----------

func (s *Server) medsPage(w http.ResponseWriter, r *http.Request) {
	meds, _ := db.ListMedications(s.d, s.auth.UserID(r))
	s.render(w, "meds", "Leki", "meds", map[string]any{"Meds": meds})
}

func (s *Server) medNewPage(w http.ResponseWriter, r *http.Request) {
	members, _ := db.ListMembers(s.d, s.auth.UserID(r))
	s.render(w, "med_new", "Nowy lek", "meds", map[string]any{"Members": members})
}

func (s *Server) medCreate(w http.ResponseWriter, r *http.Request) {
	uid := s.auth.UserID(r)
	_ = r.ParseForm()
	memberID := atoi64(r.FormValue("member_id"))
	// Własność profilu.
	if _, err := db.GetMember(s.d, uid, memberID); err != nil {
		http.Error(w, "zły profil", http.StatusBadRequest)
		return
	}
	name := strings.TrimSpace(r.FormValue("name"))
	if name == "" {
		http.Redirect(w, r, "/meds/new", http.StatusSeeOther)
		return
	}
	times := []string{}
	for _, t := range r.Form["time"] {
		if strings.TrimSpace(t) != "" {
			times = append(times, strings.TrimSpace(t))
		}
	}
	_, err := db.CreateMedication(s.d, memberID, name, r.FormValue("dosage"), r.FormValue("notes"), r.FormValue("end_date"), times)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	_ = db.GenerateDosesForWindow(s.d, 1)
	http.Redirect(w, r, "/meds", http.StatusSeeOther)
}

func (s *Server) medToggleActive(w http.ResponseWriter, r *http.Request) {
	_ = db.SetMedActive(s.d, s.auth.UserID(r), atoi64(chi.URLParam(r, "id")), r.FormValue("active") == "1")
	http.Redirect(w, r, "/meds", http.StatusSeeOther)
}

func (s *Server) medDelete(w http.ResponseWriter, r *http.Request) {
	_ = db.DeleteMedication(s.d, s.auth.UserID(r), atoi64(chi.URLParam(r, "id")))
	http.Redirect(w, r, "/meds", http.StatusSeeOther)
}

// ---------- Rodzina ----------

func (s *Server) familyPage(w http.ResponseWriter, r *http.Request) {
	members, _ := db.ListMembers(s.d, s.auth.UserID(r))
	s.render(w, "family", "Rodzina", "family", map[string]any{"Members": members})
}

func (s *Server) familyCreate(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.FormValue("name"))
	if name != "" {
		_, _ = db.CreateMember(s.d, s.auth.UserID(r), name, r.FormValue("relation"))
	}
	http.Redirect(w, r, "/family", http.StatusSeeOther)
}

func (s *Server) familyDelete(w http.ResponseWriter, r *http.Request) {
	_ = db.DeleteMember(s.d, s.auth.UserID(r), atoi64(chi.URLParam(r, "id")))
	http.Redirect(w, r, "/family", http.StatusSeeOther)
}

// ---------- Ustawienia + push ----------

func (s *Server) settingsPage(w http.ResponseWriter, r *http.Request) {
	s.render(w, "settings", "Ustawienia", "settings", map[string]any{
		"PushAvailable": s.push.Available(),
		"Every":         s.cfg.ReminderEvery, "StopH": s.cfg.ReminderStop,
		"QuietFrom": s.cfg.QuietFrom, "QuietTo": s.cfg.QuietTo,
	})
}

func (s *Server) pushPubKey(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"enabled": s.push.Available(), "key": s.cfg.VAPIDPublic})
}

func (s *Server) pushSubscribe(w http.ResponseWriter, r *http.Request) {
	uid := s.auth.UserID(r)
	var sub struct {
		Endpoint string `json:"endpoint"`
		Keys     struct {
			P256dh string `json:"p256dh"`
			Auth   string `json:"auth"`
		} `json:"keys"`
	}
	if err := json.NewDecoder(r.Body).Decode(&sub); err != nil || sub.Endpoint == "" {
		http.Error(w, "zła subskrypcja", http.StatusBadRequest)
		return
	}
	if err := db.SavePush(s.d, uid, sub.Endpoint, sub.Keys.P256dh, sub.Keys.Auth); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) pushTest(w http.ResponseWriter, r *http.Request) {
	s.push.SendToUser(s.auth.UserID(r), "Lekoteka 💊", "Testowe powiadomienie — działa!", "https://lekoteka.slyk.pl/", "test")
	w.WriteHeader(http.StatusNoContent)
}
