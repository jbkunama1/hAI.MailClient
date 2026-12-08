package main

import (
	"crypto/subtle"
	"embed"
	"encoding/json"
	"io/fs"
	"log"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed static
var staticFS embed.FS

type Account struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	IMAPHost string `json:"imap_host"`
	SMTPHost string `json:"smtp_host"`
}

type Msg struct {
	ID          int64    `json:"id"`
	Account     string   `json:"account"`
	Folder      string   `json:"folder"`
	From        string   `json:"from"`
	To          string   `json:"to"`
	Subject     string   `json:"subject"`
	Body        string   `json:"body"`
	Date        int64    `json:"date"`
	Unread      bool     `json:"unread"`
	Starred     bool     `json:"starred"`
	Attachments []string `json:"attachments"`
}

type Settings struct {
	Theme     string `json:"theme"`
	Density   string `json:"density"`
	Signature string `json:"signature"`
}

type Data struct {
	Next     int64     `json:"next"`
	Accounts []Account `json:"accounts"`
	Msgs     []Msg     `json:"msgs"`
	Settings Settings  `json:"settings"`
}

type Store struct {
	mu   sync.RWMutex
	path string
	D    Data
}

func (s *Store) save() {
	b, err := json.MarshalIndent(s.D, "", "  ")
	if err != nil {
		log.Println("save:", err)
		return
	}
	if err := os.WriteFile(s.path, b, 0o644); err != nil {
		log.Println("save:", err)
	}
}

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func seed() Data {
	t := time.Now().Unix()
	m := func(id int64, acc, folder, from, to, subj, body string, ago int64, unread, star bool, att ...string) Msg {
		if att == nil {
			att = []string{}
		}
		return Msg{id, acc, folder, from, to, subj, body, t - ago, unread, star, att}
	}
	return Data{
		Next: 100,
		Accounts: []Account{
			{"a1", "Privat", "daniel@example.com", "imap.example.com", "smtp.example.com"},
			{"a2", "Shop", "shop@example.com", "imap.example.com", "smtp.example.com"},
		},
		Msgs: []Msg{
			m(1, "a1", "inbox", "Portainer <noreply@portainer.io>", "daniel@example.com", "Stack 'shop-bot' neu gestartet", "Der Container shop-bot wurde nach einem Healthcheck-Fehler neu gestartet.", 1800, true, false),
			m(2, "a2", "inbox", "Etsy <transaction@etsy.com>", "shop@example.com", "Neue Bestellung #4711", "1x 3D-Druck Halterung. Versand bis Freitag.", 7200, true, true, "rechnung-4711.pdf"),
			m(3, "a1", "inbox", "Schulleitung <leitung@realschule.example>", "daniel@example.com", "Konferenz am Donnerstag", "Die Gesamtlehrerkonferenz findet Donnerstag um 15:30 Uhr statt.", 90000, false, false, "tagesordnung.pdf"),
			m(4, "a1", "inbox", "GitHub <notifications@github.com>", "daniel@example.com", "CI build erfolgreich", "Workflow 'build' wurde erfolgreich abgeschlossen.", 180000, false, false),
			m(5, "a1", "inbox", "KSC <info@ksc.example>", "daniel@example.com", "Tickets Heimspiel", "Deine Tickets sind verfügbar.", 400000, false, true, "tickets.pdf"),
			m(6, "a1", "sent", "daniel@example.com", "team@example.com", "Re: Projektplan Technik", "Passt so, bitte ESP32-Module bestellen.", 250000, false, false),
			m(7, "a1", "drafts", "daniel@example.com", "kollege@example.com", "Unterrichtsentwurf", "Entwurf für Klasse 8 ...", 3000, false, false),
			m(8, "a2", "inbox", "Kunde <kunde@example.org>", "shop@example.com", "Frage zur Lieferzeit", "Hallo, wann wird meine Bestellung versendet?", 20000, true, false),
		},
		Settings: Settings{"outlook", "comfortable", "-- \nDaniel Lienhard"},
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func decode(r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(nil, r.Body, 1<<20)
	return json.NewDecoder(r.Body).Decode(v) == nil
}

func eq(a, b string) bool { return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }

func main() {
	token, admin := env("TOKEN", "demo"), env("ADMIN_TOKEN", "admin")
	st := &Store{path: env("DATA_FILE", "/data/db.json")}
	if b, err := os.ReadFile(st.path); err == nil && json.Unmarshal(b, &st.D) == nil {
		log.Println("loaded", st.path)
	} else {
		st.D = seed()
	}
	st.save()

	user := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			t := r.Header.Get("x-token")
			if !eq(t, token) && !eq(t, admin) {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			h(w, r)
		}
	}
	adm := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if !eq(r.Header.Get("x-token"), admin) {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			h(w, r)
		}
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })

	mux.HandleFunc("GET /api/accounts", user(func(w http.ResponseWriter, r *http.Request) {
		st.mu.RLock()
		defer st.mu.RUnlock()
		writeJSON(w, st.D.Accounts)
	}))

	mux.HandleFunc("GET /api/messages", user(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		acc, folder := q.Get("account"), q.Get("folder")
		sq := parseSearch(strings.TrimSpace(q.Get("q")))
		if q.Get("all") == "1" {
			acc, folder = "", "*"
		}
		if folder == "" {
			folder = "inbox"
		}
		out := []Msg{}
		st.mu.RLock()
		for _, m := range st.D.Msgs {
			if acc != "" && m.Account != acc {
				continue
			}
			if folder == "starred" {
				if !m.Starred || m.Folder == "trash" {
					continue
				}
			} else if folder != "*" && m.Folder != folder {
				continue
			}
			if folder == "*" && m.Folder == "trash" {
				continue
			}
			if !sq.match(m) {
				continue
			}
			out = append(out, m)
		}
		st.mu.RUnlock()
		sort.Slice(out, func(i, j int) bool { return out[i].Date > out[j].Date })
		writeJSON(w, out)
	}))

	mux.HandleFunc("GET /api/counts", user(func(w http.ResponseWriter, r *http.Request) {
		acc := r.URL.Query().Get("account")
		out := map[string]int{}
		st.mu.RLock()
		defer st.mu.RUnlock()
		for _, m := range st.D.Msgs {
			if m.Unread && (acc == "" || m.Account == acc) {
				out[m.Folder]++
			}
		}
		writeJSON(w, out)
	}))

	mux.HandleFunc("POST /api/messages/send", user(func(w http.ResponseWriter, r *http.Request) {
		var p struct {
			Account, To, Subject, Body string
			Draft                      bool
			Replace                    int64
		}
		if !decode(r, &p) {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		st.mu.Lock()
		defer st.mu.Unlock()
		from := ""
		for _, a := range st.D.Accounts {
			if a.ID == p.Account {
				from = a.Email
			}
		}
		if from == "" {
			http.Error(w, "unknown account", http.StatusBadRequest)
			return
		}
		if !p.Draft {
			if err := deliver(p.Account, from, p.To, p.Subject, p.Body); err != nil {
				http.Error(w, "SMTP: "+err.Error(), http.StatusBadGateway)
				return
			}
		}
		if p.Replace != 0 {
			keep := st.D.Msgs[:0]
			for _, m := range st.D.Msgs {
				if !(m.ID == p.Replace && m.Folder == "drafts") {
					keep = append(keep, m)
				}
			}
			st.D.Msgs = keep
		}
		st.D.Next++
		folder := "sent"
		if p.Draft {
			folder = "drafts"
		}
		subj := p.Subject
		if subj == "" {
			subj = "(kein Betreff)"
		}
		m := Msg{st.D.Next, p.Account, folder, from, p.To, subj, p.Body, time.Now().Unix(), false, false, []string{}}
		st.D.Msgs = append(st.D.Msgs, m)
		st.save()
		writeJSON(w, m)
	}))

	mux.HandleFunc("POST /api/messages/bulk", user(func(w http.ResponseWriter, r *http.Request) {
		var b struct {
			IDs    []int64 `json:"ids"`
			Action string  `json:"action"`
		}
		if !decode(r, &b) {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		st.mu.Lock()
		defer st.mu.Unlock()
		for _, id := range b.IDs {
			applyAction(&st.D, id, b.Action)
		}
		st.save()
		w.WriteHeader(http.StatusNoContent)
	}))

	mux.HandleFunc("POST /api/messages/{id}", user(func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
		var p struct {
			Unread  *bool   `json:"unread"`
			Starred *bool   `json:"starred"`
			Folder  *string `json:"folder"`
		}
		if !decode(r, &p) {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		st.mu.Lock()
		defer st.mu.Unlock()
		for i := range st.D.Msgs {
			m := &st.D.Msgs[i]
			if m.ID == id {
				if p.Unread != nil {
					m.Unread = *p.Unread
				}
				if p.Starred != nil {
					m.Starred = *p.Starred
				}
				if p.Folder != nil {
					m.Folder = *p.Folder
				}
				st.save()
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		http.NotFound(w, r)
	}))

	mux.HandleFunc("DELETE /api/messages/{id}", user(func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
		st.mu.Lock()
		defer st.mu.Unlock()
		applyAction(&st.D, id, "trash")
		st.save()
		w.WriteHeader(http.StatusNoContent)
	}))

	mux.HandleFunc("GET /api/settings", user(func(w http.ResponseWriter, r *http.Request) {
		st.mu.RLock()
		defer st.mu.RUnlock()
		writeJSON(w, st.D.Settings)
	}))
	mux.HandleFunc("PUT /api/settings", user(func(w http.ResponseWriter, r *http.Request) {
		var s Settings
		if !decode(r, &s) {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		st.mu.Lock()
		defer st.mu.Unlock()
		st.D.Settings = s
		st.save()
		w.WriteHeader(http.StatusNoContent)
	}))

	mux.HandleFunc("POST /api/admin/accounts", adm(func(w http.ResponseWriter, r *http.Request) {
		var a Account
		if !decode(r, &a) || a.Email == "" {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		st.mu.Lock()
		defer st.mu.Unlock()
		st.D.Next++
		a.ID = "a" + strconv.FormatInt(st.D.Next, 10)
		st.D.Accounts = append(st.D.Accounts, a)
		st.save()
		writeJSON(w, a)
	}))
	mux.HandleFunc("DELETE /api/admin/accounts/{id}", adm(func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		st.mu.Lock()
		defer st.mu.Unlock()
		accs := []Account{}
		for _, a := range st.D.Accounts {
			if a.ID != id {
				accs = append(accs, a)
			}
		}
		msgs := []Msg{}
		for _, m := range st.D.Msgs {
			if m.Account != id {
				msgs = append(msgs, m)
			}
		}
		st.D.Accounts, st.D.Msgs = accs, msgs
		st.save()
		w.WriteHeader(http.StatusNoContent)
	}))
	mux.HandleFunc("GET /api/admin/stats", adm(func(w http.ResponseWriter, r *http.Request) {
		type row struct {
			ID       string `json:"id"`
			Email    string `json:"email"`
			Messages int    `json:"messages"`
			Unread   int    `json:"unread"`
		}
		st.mu.RLock()
		defer st.mu.RUnlock()
		rows := []row{}
		for _, a := range st.D.Accounts {
			x := row{ID: a.ID, Email: a.Email}
			for _, m := range st.D.Msgs {
				if m.Account == a.ID {
					x.Messages++
					if m.Unread {
						x.Unread++
					}
				}
			}
			rows = append(rows, x)
		}
		writeJSON(w, map[string]any{"accounts": rows, "total": len(st.D.Msgs), "version": "0.3.0-go"})
	}))
	mux.HandleFunc("POST /api/admin/reset", adm(func(w http.ResponseWriter, r *http.Request) {
		st.mu.Lock()
		defer st.mu.Unlock()
		st.D = seed()
		st.save()
		w.WriteHeader(http.StatusNoContent)
	}))

	registerMail(mux, st, user, adm, env("SECRET_KEY", admin))

	sub, err := fs.Sub(staticFS, "static")
	if err != nil {
		log.Fatal(err)
	}
	mux.Handle("GET /", http.FileServer(http.FS(sub)))

	addr := env("BIND", ":8080")
	log.Println("webmail listening on", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func applyAction(d *Data, id int64, action string) {
	for i := range d.Msgs {
		m := &d.Msgs[i]
		if m.ID != id {
			continue
		}
		switch action {
		case "trash", "delete":
			if m.Folder == "trash" {
				d.Msgs = append(d.Msgs[:i], d.Msgs[i+1:]...)
			} else {
				m.Folder = "trash"
			}
		case "read":
			m.Unread = false
		case "unread":
			m.Unread = true
		case "star":
			m.Starred = true
		case "unstar":
			m.Starred = false
		}
		return
	}
}
