package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net"
	"net/http"
	"net/smtp"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/emersion/go-imap"
	"github.com/emersion/go-imap/client"
	"github.com/emersion/go-message/mail"
)

type Creds struct {
	Username string   `json:"username"`
	Pass     string   `json:"pass"`
	IMAP     string   `json:"imap"`
	SMTP     string   `json:"smtp"`
	Seen     []uint32 `json:"seen"`
}

type MailState struct {
	mu   sync.Mutex
	path string
	key  [32]byte
	C    map[string]*Creds
}

var ms *MailState

func (m *MailState) save() {
	b, _ := json.MarshalIndent(m.C, "", "  ")
	if err := os.WriteFile(m.path, b, 0o600); err != nil {
		log.Println("mail-state:", err)
	}
}

func (m *MailState) encrypt(plain string) (string, error) {
	blk, err := aes.NewCipher(m.key[:])
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(blk)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(gcm.Seal(nonce, nonce, []byte(plain), nil)), nil
}

func (m *MailState) decrypt(enc string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(enc)
	if err != nil {
		return "", err
	}
	blk, err := aes.NewCipher(m.key[:])
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(blk)
	if err != nil {
		return "", err
	}
	if len(raw) < gcm.NonceSize() {
		return "", errors.New("ciphertext zu kurz")
	}
	out, err := gcm.Open(nil, raw[:gcm.NonceSize()], raw[gcm.NonceSize():], nil)
	return string(out), err
}

func withPort(h, def string) string {
	if !strings.Contains(h, ":") {
		return h + ":" + def
	}
	return h
}

func clean(s string) string { return strings.NewReplacer("\r", " ", "\n", " ").Replace(s) }

func (m *MailState) snapshot(acc string) (Creds, string, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.C[acc]
	if !ok {
		return Creds{}, "", false
	}
	cc := *c
	cc.Seen = append([]uint32(nil), c.Seen...)
	pass, err := m.decrypt(c.Pass)
	if err != nil {
		log.Println("decrypt:", err)
		return cc, "", false
	}
	return cc, pass, true
}

func parseBody(r io.Reader) (string, []string) {
	text, atts := "", []string{}
	mr, _ := mail.CreateReader(r)
	if mr == nil {
		return "(Nachricht nicht lesbar)", atts
	}
	for {
		p, err := mr.NextPart()
		if err != nil {
			break
		}
		switch h := p.Header.(type) {
		case *mail.InlineHeader:
			ct, _, _ := h.ContentType()
			if ct == "text/plain" && text == "" {
				b, _ := io.ReadAll(io.LimitReader(p.Body, 1<<20))
				text = string(b)
			}
		case *mail.AttachmentHeader:
			if fn, _ := h.Filename(); fn != "" {
				atts = append(atts, fn)
			}
		}
	}
	if text == "" {
		text = "(HTML-Nachricht ohne Text-Teil)"
	}
	return text, atts
}

func fmtAddr(a *imap.Address) string {
	if a == nil {
		return ""
	}
	if a.PersonalName != "" {
		return a.PersonalName + " <" + a.Address() + ">"
	}
	return a.Address()
}

func (m *MailState) sync(st *Store, accID string) (int, error) {
	cc, pass, ok := m.snapshot(accID)
	if !ok || cc.IMAP == "" {
		return 0, errors.New("kein IMAP-Zugang konfiguriert")
	}
	addr := withPort(cc.IMAP, "993")
	host, _, _ := net.SplitHostPort(addr)
	var c *client.Client
	var err error
	if strings.HasSuffix(addr, ":143") {
		if c, err = client.Dial(addr); err == nil {
			err = c.StartTLS(&tls.Config{ServerName: host})
		}
	} else {
		c, err = client.DialTLS(addr, nil)
	}
	if err != nil {
		return 0, err
	}
	defer c.Logout()
	if err := c.Login(cc.Username, pass); err != nil {
		return 0, err
	}
	mbox, err := c.Select("INBOX", true)
	if err != nil {
		return 0, err
	}
	if mbox.Messages == 0 {
		return 0, nil
	}
	first := uint32(1)
	if mbox.Messages > 50 {
		first = mbox.Messages - 49
	}
	seq := new(imap.SeqSet)
	seq.AddRange(first, mbox.Messages)
	section := &imap.BodySectionName{Peek: true}
	items := []imap.FetchItem{section.FetchItem(), imap.FetchEnvelope, imap.FetchUid, imap.FetchFlags}
	ch := make(chan *imap.Message, 10)
	done := make(chan error, 1)
	go func() { done <- c.Fetch(seq, items, ch) }()

	seen := map[uint32]bool{}
	for _, u := range cc.Seen {
		seen[u] = true
	}
	var fresh []Msg
	var uids []uint32
	for msg := range ch {
		if seen[msg.Uid] || msg.Envelope == nil {
			continue
		}
		body, atts := "", []string{}
		if r := msg.GetBody(section); r != nil {
			body, atts = parseBody(r)
		}
		unread := true
		for _, f := range msg.Flags {
			if f == imap.SeenFlag {
				unread = false
			}
		}
		from, to := "", ""
		if len(msg.Envelope.From) > 0 {
			from = fmtAddr(msg.Envelope.From[0])
		}
		if len(msg.Envelope.To) > 0 {
			to = fmtAddr(msg.Envelope.To[0])
		}
		d := msg.Envelope.Date.Unix()
		if d <= 0 {
			d = time.Now().Unix()
		}
		subj := msg.Envelope.Subject
		if subj == "" {
			subj = "(kein Betreff)"
		}
		fresh = append(fresh, Msg{Account: accID, Folder: "inbox", From: from, To: to, Subject: subj,
			Body: body, Date: d, Unread: unread, Attachments: atts})
		uids = append(uids, msg.Uid)
	}
	if err := <-done; err != nil {
		return 0, err
	}

	st.mu.Lock()
	for i := range fresh {
		st.D.Next++
		fresh[i].ID = st.D.Next
		st.D.Msgs = append(st.D.Msgs, fresh[i])
	}
	st.save()
	st.mu.Unlock()

	m.mu.Lock()
	if cur, ok := m.C[accID]; ok {
		cur.Seen = append(cur.Seen, uids...)
		if len(cur.Seen) > 5000 {
			cur.Seen = cur.Seen[len(cur.Seen)-5000:]
		}
		m.save()
	}
	m.mu.Unlock()
	return len(fresh), nil
}

func deliver(accID, from, to, subject, body string) error {
	cc, pass, ok := ms.snapshot(accID)
	if !ok || cc.SMTP == "" {
		return nil
	}
	addr := withPort(cc.SMTP, "587")
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	var rcpt []string
	for _, r := range strings.Split(to, ",") {
		if r = strings.TrimSpace(clean(r)); r != "" {
			rcpt = append(rcpt, r)
		}
	}
	if len(rcpt) == 0 {
		return errors.New("kein Empfänger")
	}
	hdr := fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nDate: %s\r\nMessage-ID: <%d@webmail>\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=utf-8\r\nContent-Transfer-Encoding: 8bit\r\n\r\n",
		clean(from), clean(strings.Join(rcpt, ", ")), mime.QEncoding.Encode("utf-8", clean(subject)),
		time.Now().Format(time.RFC1123Z), time.Now().UnixNano())
	msg := []byte(hdr + strings.ReplaceAll(strings.ReplaceAll(body, "\r\n", "\n"), "\n", "\r\n"))
	auth := smtp.PlainAuth("", cc.Username, pass, host)
	if port != "465" {
		return smtp.SendMail(addr, auth, from, rcpt, msg)
	}
	conn, err := tls.Dial("tcp", addr, &tls.Config{ServerName: host})
	if err != nil {
		return err
	}
	c, err := smtp.NewClient(conn, host)
	if err != nil {
		return err
	}
	defer c.Close()
	if err := c.Auth(auth); err != nil {
		return err
	}
	if err := c.Mail(from); err != nil {
		return err
	}
	for _, r := range rcpt {
		if err := c.Rcpt(r); err != nil {
			return err
		}
	}
	w, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := w.Write(msg); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return c.Quit()
}

func registerMail(mux *http.ServeMux, st *Store, user, adm func(http.HandlerFunc) http.HandlerFunc, secret string) {
	ms = &MailState{
		path: env("MAIL_STATE", filepath.Join(filepath.Dir(st.path), "mail-state.json")),
		key:  sha256.Sum256([]byte(secret)),
		C:    map[string]*Creds{},
	}
	if b, err := os.ReadFile(ms.path); err == nil {
		_ = json.Unmarshal(b, &ms.C)
	}

	syncAll := func(only string) (int, error) {
		st.mu.RLock()
		ids := []string{}
		for _, a := range st.D.Accounts {
			if only == "" || a.ID == only {
				ids = append(ids, a.ID)
			}
		}
		st.mu.RUnlock()
		total := 0
		var last error
		for _, id := range ids {
			if _, _, ok := ms.snapshot(id); !ok {
				if only != "" {
					return 0, errors.New("kein Zugang für dieses Konto")
				}
				continue
			}
			n, err := ms.sync(st, id)
			if err != nil {
				log.Println("sync", id, err)
				last = err
				continue
			}
			total += n
		}
		return total, last
	}

	mux.HandleFunc("POST /api/sync", user(func(w http.ResponseWriter, r *http.Request) {
		n, err := syncAll(r.URL.Query().Get("account"))
		if err != nil {
			http.Error(w, "IMAP: "+err.Error(), http.StatusBadGateway)
			return
		}
		writeJSON(w, map[string]int{"new": n})
	}))

	mux.HandleFunc("POST /api/admin/accounts/{id}/credentials", adm(func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		var p struct {
			Username string `json:"username"`
			Password string `json:"password"`
			IMAPHost string `json:"imap_host"`
			SMTPHost string `json:"smtp_host"`
		}
		if !decode(r, &p) {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		ms.mu.Lock()
		defer ms.mu.Unlock()
		c := ms.C[id]
		if c == nil {
			c = &Creds{}
			ms.C[id] = c
		}
		c.Username, c.IMAP, c.SMTP = p.Username, strings.TrimSpace(p.IMAPHost), strings.TrimSpace(p.SMTPHost)
		if p.Password != "" {
			enc, err := ms.encrypt(p.Password)
			if err != nil {
				http.Error(w, "encrypt", http.StatusInternalServerError)
				return
			}
			c.Pass = enc
		}
		c.Seen = nil
		ms.save()
		w.WriteHeader(http.StatusNoContent)
	}))

	if iv := env("SYNC_INTERVAL", "5m"); iv != "off" {
		d, err := time.ParseDuration(iv)
		if err != nil || d < 30*time.Second {
			d = 5 * time.Minute
		}
		go func() {
			for range time.Tick(d) {
				if _, err := syncAll(""); err != nil {
					log.Println("auto-sync:", err)
				}
			}
		}()
	}
}
