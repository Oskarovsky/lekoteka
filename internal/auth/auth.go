// Package auth: hasła (bcrypt) i sesja w podpisanym ciasteczku (HMAC).
package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const Cookie = "lekoteka_session"
const ttl = 30 * 24 * time.Hour

func HashPassword(pw string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	return string(b), err
}

func CheckPassword(hash, pw string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw)) == nil
}

type Manager struct {
	secret []byte
	secure bool
}

func NewManager(secret string, secure bool) *Manager {
	return &Manager{secret: []byte(secret), secure: secure}
}

func (m *Manager) sign(v string) string {
	h := hmac.New(sha256.New, m.secret)
	h.Write([]byte(v))
	return base64.RawURLEncoding.EncodeToString(h.Sum(nil))
}

func (m *Manager) Issue(w http.ResponseWriter, userID int64) {
	exp := strconv.FormatInt(time.Now().Add(ttl).Unix(), 10)
	payload := strconv.FormatInt(userID, 10) + "|" + exp
	val := base64.RawURLEncoding.EncodeToString([]byte(payload)) + "." + m.sign(payload)
	http.SetCookie(w, &http.Cookie{
		Name: Cookie, Value: val, Path: "/", HttpOnly: true,
		SameSite: http.SameSiteLaxMode, Secure: m.secure, Expires: time.Now().Add(ttl),
	})
}

func (m *Manager) Clear(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: Cookie, Value: "", Path: "/", MaxAge: -1})
}

// UserID zwraca id zalogowanego użytkownika (0 = brak/niepoprawna sesja).
func (m *Manager) UserID(r *http.Request) int64 {
	c, err := r.Cookie(Cookie)
	if err != nil {
		return 0
	}
	parts := strings.SplitN(c.Value, ".", 2)
	if len(parts) != 2 {
		return 0
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return 0
	}
	payload := string(raw)
	if !hmac.Equal([]byte(parts[1]), []byte(m.sign(payload))) {
		return 0
	}
	seg := strings.SplitN(payload, "|", 2)
	if len(seg) != 2 {
		return 0
	}
	exp, _ := strconv.ParseInt(seg[1], 10, 64)
	if time.Now().Unix() >= exp {
		return 0
	}
	id, _ := strconv.ParseInt(seg[0], 10, 64)
	return id
}

// CSRFToken: stały token per-sekret (double-submit).
func (m *Manager) CSRFToken() string { return m.sign("csrf") }
func (m *Manager) CheckCSRF(r *http.Request) bool {
	return hmac.Equal([]byte(r.FormValue("csrf")), []byte(m.CSRFToken()))
}
