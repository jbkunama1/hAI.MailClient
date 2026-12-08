package main

import (
	"strings"
	"time"
)

type clause struct {
	field, val string
	neg        bool
}

type Search struct{ cl []clause }

func tokenize(s string) []string {
	var out []string
	var cur strings.Builder
	inQ := false
	for _, r := range s {
		switch {
		case r == '"':
			inQ = !inQ
		case (r == ' ' || r == '\t') && !inQ:
			if cur.Len() > 0 {
				out = append(out, cur.String())
				cur.Reset()
			}
		default:
			cur.WriteRune(r)
		}
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

func parseSearch(raw string) Search {
	var s Search
	for _, tok := range tokenize(raw) {
		neg := false
		if len(tok) > 1 && tok[0] == '-' {
			neg, tok = true, tok[1:]
		}
		if i := strings.Index(tok, ":"); i > 0 {
			f := strings.ToLower(tok[:i])
			switch f {
			case "from", "to", "subject", "betreff", "body", "is", "has", "before", "after":
				if v := strings.ToLower(strings.TrimSpace(tok[i+1:])); v != "" {
					s.cl = append(s.cl, clause{f, v, neg})
				}
				continue
			}
		}
		s.cl = append(s.cl, clause{"", strings.ToLower(tok), neg})
	}
	return s
}

func (s Search) match(m Msg) bool {
	for _, c := range s.cl {
		if c.test(m) == c.neg {
			return false
		}
	}
	return true
}

func (c clause) test(m Msg) bool {
	has := func(h string) bool { return strings.Contains(strings.ToLower(h), c.val) }
	switch c.field {
	case "from":
		return has(m.From)
	case "to":
		return has(m.To)
	case "subject", "betreff":
		return has(m.Subject)
	case "body":
		return has(m.Body)
	case "is":
		switch c.val {
		case "unread", "ungelesen":
			return m.Unread
		case "read", "gelesen":
			return !m.Unread
		case "starred", "markiert":
			return m.Starred
		}
		return false
	case "has":
		return (c.val == "attachment" || c.val == "anhang") && len(m.Attachments) > 0
	case "before":
		t, err := time.ParseInLocation("2006-01-02", c.val, time.Local)
		return err == nil && m.Date < t.Unix()
	case "after":
		t, err := time.ParseInLocation("2006-01-02", c.val, time.Local)
		return err == nil && m.Date >= t.Unix()
	}
	return has(m.From) || has(m.Subject) || has(m.Body) || has(strings.Join(m.Attachments, " "))
}
