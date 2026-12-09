package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	pbkdfIter   = 210000
	cookieName  = "hai_session"
	sessionLife = 7 * 24 * time.Hour
)

type User struct {
	Name string `json:"name"`
	Hash string `json:"hash"`
	Role string `json:"role"`
}

type session struct {
	User, Role string
	Exp        time.Time
}

type failInfo struct {
	n     int
	until time.Time
}

type Auth struct {
	mu       sync.Mutex
	path     string
	users    map[string]*User
	sessions map[string]session
	fails    map[string]*failInfo
}

var (
	au        *Auth
	dummyHash string
)

func pbkdf2SHA256(pw, salt []byte, iter, keyLen int) []byte {
	prf := hmac.New(sha256.New, pw)
	hLen := prf.Size()
	n := (keyLen + hLen - 1) / hLen
	var dk []byte
	buf := make([]byte, 4)
	for b := 1; b <= n; b++ {
		prf.Reset()
		prf.Write(salt)
		buf[0], buf[1], buf[2], buf[3] = byte(b>>24), byte(b>>16), byte(b>>8), byte(b)
		prf.Write(buf)
		u := prf.Sum(nil)
		t := append([]byte(nil), u...)
		for i := 2; i <= iter; i++ {
			prf.Reset()
			prf.Write(u)
			u = prf.Sum(u[:0])
			for j := range t {
				t[j] ^= u[j]
			}
		}
		dk = append(dk, t...)
	}
	return dk[:keyLen]
}

func hashPassword(pw string) string {
	salt := make([]byte, 16)
	_, _ = rand.Read(salt)
	dk := pbkdf2SHA256([]byte(pw), salt, pbkdfIter, 32)
	return fmt.Sprintf("pbkdf2$%d$%s$%s", pbkdfIter, hex.EncodeToString(salt), hex.EncodeToString(dk))
}

func verifyPassword(pw, enc string) bool {
	p := strings.Split(enc, "$")
	if len(p) != 4 || p[0] != "pbkdf2" {
		return false
	}
	iter, err := strconv.Atoi(p[1])
	if err != nil || iter < 1 || iter > 2000000 {
		return false
	}
	salt, err1 := hex.DecodeString(p[2])
	want, err2 := hex.DecodeString(p[3])
	if err1 != nil || err2 != nil || len(want) == 0 {
		return false
	}
	got := pbkdf2SHA256([]byte(pw), salt, iter, len(want))
	return subtle.ConstantTimeCompare(got, want) == 1
}

func (a *Auth) save() {
	b, _ := json.MarshalIndent(a.users, "", "  ")
	if err := os.WriteFile(a.path, b, 0o600); err != nil {
		log.Println("users:", err)
	}
}

func newToken() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func clientIP(r *http.Request) string {
	if v := r.Header.Get("CF-Connecting-IP"); v != "" {
		return v
	}
	h, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return h
}

func currentSession(r *http.Request) (session, bool) {
	c, err := r.Cookie(cookieName)
	if err != nil || au == nil {
		return session{}, false
	}
	au.mu.Lock()
	defer au.mu.Unlock()
	s, ok := au.sessions[c.Value]
	if !ok {
		return session{}, false
	}
	if time.Now().After(s.Exp) {
		delete(au.sessions, c.Value)
		return session{}, false
	}
	return s, true
}

func authUser(token, admin string) func(http.HandlerFunc) http.HandlerFunc {
	return func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if t := r.Header.Get("x-token"); t != "" && (eq(t, token) || eq(t, admin)) {
				h(w, r)
				return
			}
			if _, ok := currentSession(r); ok {
				h(w, r)
				return
			}
			http.Error(w, "unauthorized", http.StatusUnauthorized)
		}
	}
}

func authAdmin(token, admin string) func(http.HandlerFunc) http.HandlerFunc {
	return func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if t := r.Header.Get("x-token"); t != "" && eq(t, admin) {
				h(w, r)
				return
			}
			if s, ok := currentSession(r); ok && s.Role == "admin" {
				h(w, r)
				return
			}
			http.Error(w, "unauthorized", http.StatusUnauthorized)
		}
	}
}

func pageGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" || r.URL.Path == "/index.html" {
			w.Header().Set("Cache-Control", "no-store")
			if _, ok := currentSession(r); !ok {
				http.Redirect(w, r, "/login.html", http.StatusFound)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func registerAuth(mux *http.ServeMux, st *Store, user, adm func(http.HandlerFunc) http.HandlerFunc, adminToken string) {
	au = &Auth{
		path:     env("USERS_FILE", filepath.Join(filepath.Dir(st.path), "users.json")),
		users:    map[string]*User{},
		sessions: map[string]session{},
		fails:    map[string]*failInfo{},
	}
	if b, err := os.ReadFile(au.path); err == nil {
		_ = json.Unmarshal(b, &au.users)
	}
	if len(au.users) == 0 {
		name := strings.ToLower(strings.TrimSpace(env("APP_USER", "admin")))
		au.users[name] = &User{Name: name, Hash: hashPassword(env("APP_PASSWORD", adminToken)), Role: "admin"}
		au.save()
		log.Println("auth: Start-Benutzer angelegt:", name)
	}
	dummyHash = hashPassword("dummy")

	mux.HandleFunc("POST /api/login", func(w http.ResponseWriter, r *http.Request) {
		var p struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}
		if !decode(r, &p) {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		ip := clientIP(r)
		au.mu.Lock()
		if fi := au.fails[ip]; fi != nil && time.Now().Before(fi.until) {
			au.mu.Unlock()
			http.Error(w, "Zu viele Fehlversuche, bitte in 5 Minuten erneut versuchen", http.StatusTooManyRequests)
			return
		}
		u := au.users[strings.ToLower(strings.TrimSpace(p.Username))]
		au.mu.Unlock()

		ok := false
		if u != nil {
			ok = verifyPassword(p.Password, u.Hash)
		} else {
			verifyPassword(p.Password, dummyHash)
		}
		if !ok {
			au.mu.Lock()
			fi := au.fails[ip]
			if fi == nil {
				fi = &failInfo{}
				au.fails[ip] = fi
			}
			fi.n++
			if fi.n >= 5 {
				fi.n = 0
				fi.until = time.Now().Add(5 * time.Minute)
			}
			au.mu.Unlock()
			time.Sleep(400 * time.Millisecond)
			http.Error(w, "Benutzername oder Passwort falsch", http.StatusUnauthorized)
			return
		}

		tok := newToken()
		au.mu.Lock()
		delete(au.fails, ip)
		au.sessions[tok] = session{User: u.Name, Role: u.Role, Exp: time.Now().Add(sessionLife)}
		au.mu.Unlock()
		http.SetCookie(w, &http.Cookie{
			Name: cookieName, Value: tok, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode,
			Secure: r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https",
			MaxAge: int(sessionLife.Seconds()),
		})
		writeJSON(w, map[string]string{"name": u.Name, "role": u.Role})
	})

	mux.HandleFunc("POST /api/logout", func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie(cookieName); err == nil {
			au.mu.Lock()
			delete(au.sessions, c.Value)
			au.mu.Unlock()
		}
		http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: "/", HttpOnly: true, MaxAge: -1})
		w.WriteHeader(http.StatusNoContent)
	})

	mux.HandleFunc("GET /api/me", user(func(w http.ResponseWriter, r *http.Request) {
		if s, ok := currentSession(r); ok {
			writeJSON(w, map[string]string{"name": s.User, "role": s.Role})
			return
		}
		role := "user"
		if eq(r.Header.Get("x-token"), adminToken) {
			role = "admin"
		}
		writeJSON(w, map[string]string{"name": "token", "role": role})
	}))

	mux.HandleFunc("GET /api/admin/users", adm(func(w http.ResponseWriter, r *http.Request) {
		au.mu.Lock()
		defer au.mu.Unlock()
		out := []map[string]string{}
		for _, u := range au.users {
			out = append(out, map[string]string{"name": u.Name, "role": u.Role})
		}
		sort.Slice(out, func(i, j int) bool { return out[i]["name"] < out[j]["name"] })
		writeJSON(w, out)
	}))

	mux.HandleFunc("POST /api/admin/users", adm(func(w http.ResponseWriter, r *http.Request) {
		var p struct {
			Name     string `json:"name"`
			Password string `json:"password"`
			Role     string `json:"role"`
		}
		if !decode(r, &p) {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		name := strings.ToLower(strings.TrimSpace(p.Name))
		if name == "" || len(name) > 40 || strings.ContainsAny(name, " \t/\\") {
			http.Error(w, "Ungültiger Benutzername", http.StatusBadRequest)
			return
		}
		if len(p.Password) < 8 {
			http.Error(w, "Passwort: mindestens 8 Zeichen", http.StatusBadRequest)
			return
		}
		role := "user"
		if p.Role == "admin" {
			role = "admin"
		}
		hash := hashPassword(p.Password)
		au.mu.Lock()
		defer au.mu.Unlock()
		au.users[name] = &User{Name: name, Hash: hash, Role: role}
		for k, s := range au.sessions {
			if s.User == name {
				delete(au.sessions, k)
			}
		}
		au.save()
		w.WriteHeader(http.StatusNoContent)
	}))

	mux.HandleFunc("DELETE /api/admin/users/{name}", adm(func(w http.ResponseWriter, r *http.Request) {
		name := strings.ToLower(r.PathValue("name"))
		au.mu.Lock()
		defer au.mu.Unlock()
		u, ok := au.users[name]
		if !ok {
			http.NotFound(w, r)
			return
		}
		if u.Role == "admin" {
			admins := 0
			for _, x := range au.users {
				if x.Role == "admin" {
					admins++
				}
			}
			if admins <= 1 {
				http.Error(w, "Der letzte Admin kann nicht gelöscht werden", http.StatusConflict)
				return
			}
		}
		delete(au.users, name)
		for k, s := range au.sessions {
			if s.User == name {
				delete(au.sessions, k)
			}
		}
		au.save()
		w.WriteHeader(http.StatusNoContent)
	}))
}
