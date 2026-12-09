<div align="center">

# ✉️ hAI.MailClient

### 🌈 Self-hosted Webmail – *Thunderbird-Logik im Outlook-Look*

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg?style=for-the-badge&logo=opensourceinitiative&logoColor=white)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.23-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![TypeScript](https://img.shields.io/badge/TypeScript-5.x-3178C6?style=for-the-badge&logo=typescript&logoColor=white)](https://www.typescriptlang.org/)
[![Docker](https://img.shields.io/badge/Docker-ready-2496ED?style=for-the-badge&logo=docker&logoColor=white)](https://www.docker.com/)
[![GHCR](https://img.shields.io/badge/ghcr.io-image-8A2BE2?style=for-the-badge&logo=github&logoColor=white)](https://github.com/jbkunama1/hAI.MailClient/pkgs/container/hai.mailclient)
[![Build](https://img.shields.io/github/actions/workflow/status/jbkunama1/hAI.MailClient/docker.yml?style=for-the-badge&logo=githubactions&logoColor=white&label=build)](https://github.com/jbkunama1/hAI.MailClient/actions)
[![Auth](https://img.shields.io/badge/Login-Sessions%20%2B%20PBKDF2-2ea44f?style=for-the-badge&logo=letsencrypt&logoColor=white)](#-anmeldung--benutzer)
[![Stars](https://img.shields.io/github/stars/jbkunama1/hAI.MailClient?style=for-the-badge&logo=github&color=FFB000)](https://github.com/jbkunama1/hAI.MailClient/stargazers)
[![Platform](https://img.shields.io/badge/arch-amd64%20%7C%20arm64-FF6F61?style=for-the-badge&logo=linux&logoColor=white)](#-docker)
[![Made in Germany](https://img.shields.io/badge/Made%20with%20%E2%9D%A4%EF%B8%8F%20in-Baden--W%C3%BCrttemberg-DD0000?style=for-the-badge)](https://github.com/jbkunama1)

**🪶 Ein Binary · 🐳 Ein Container · 🔒 Deine Daten**

</div>

---

## ✨ Features

| | Funktion | Beschreibung |
|---|---|---|
| 🔐 | **Login & Benutzer** | Login-Seite, Sessions per Cookie, Benutzerverwaltung mit Rollen (Admin/Benutzer) |
| 📁 | **Ordner** | Posteingang, Entwürfe, Gesendet, Markiert, Papierkorb mit Ungelesen-Zähler |
| 🔎 | **Suche** | Live-Suche mit Operatoren (`from:`, `is:unread`, `has:attachment`, `after:` …) und Treffer-Markierung |
| 📬 | **IMAP-Abruf** | Letzte 50 Mails, TLS/STARTTLS, Auto-Sync alle 5 Minuten |
| 📤 | **SMTP-Versand** | Port 587 (STARTTLS) oder 465 (TLS) |
| ✍️ | **Verfassen** | Antworten (mit Zitat), Weiterleiten, Entwürfe speichern & bearbeiten |
| 👥 | **Mehrere Konten** | Umschalter & Absenderwahl |
| 🖋️ | **Signatur** | Automatisch in neue Mails eingefügt |
| ☑️ | **Mehrfachauswahl** | Sammelaktionen: gelesen, löschen |
| ⌨️ | **Tastenkürzel** | `j` `k` `c` `r` `f` `s` `u` `#` `/` |
| 🎨 | **Themes** | Outlook · Thunderbird · Dunkel · Hoher Kontrast + Dichte (komfortabel/kompakt) |
| 🛠️ | **Verwaltung** | Konten, Benutzer, Zugangsdaten, Statistik, Demo-Reset |
| 📱 | **Mobil** | Responsive Zwei-Ansichten-Layout unter 800 px |
| ❤️‍🩹 | **Observability** | `/health`-Endpoint & Docker-Healthcheck |

---

## 🏗️ Architektur

```mermaid
flowchart LR
    B["🌐 Browser<br/>TypeScript UI"] -- "Cookie-Session / REST" --> G["🐹 Go Server<br/>net/http"]
    G --> J[("💾 db.json")]
    G --> U[("👤 users.json<br/>PBKDF2")]
    G --> S[("🔐 mail-state.json<br/>AES-GCM")]
    G -- "IMAP 993/143" --> I["📥 Mailserver"]
    G -- "SMTP 587/465" --> M["📤 Mailserver"]
    style B fill:#3178C6,color:#fff
    style G fill:#00ADD8,color:#fff
    style J fill:#FFB000,color:#000
    style U fill:#2ea44f,color:#fff
    style S fill:#8A2BE2,color:#fff
    style I fill:#2ea44f,color:#fff
    style M fill:#e36209,color:#fff
```

```text
┌──────────────────────────────────────────────────────────┐
│ ✉ WebMail  [ 🔎 from:anna is:unread ]  👤 admin ⚙ 🛠 ⎋  │
├──────────────────────────────────────────────────────────┤
│ ✎ Neu  ⟳ Abrufen  ↩  ↪  🗑  ★  ●             ☑ Alle     │
├───────────┬─────────────────────┬────────────────────────┤
│ 📥 Inbox 3│ ☐ Etsy      07.12.  │ Neue Bestellung #4711  │
│ 📝 Draft  │ ☐ Portainer 07.12.  │ ● Etsy <transaction@…> │
│ 📤 Sent   │ ☐ Schule    06.12.  │ 1x 3D-Druck Halterung… │
│ ★ Starred │                     │ 📎 rechnung-4711.pdf   │
│ 🗑 Trash  │                     │                        │
└───────────┴─────────────────────┴────────────────────────┘
```

---

## 🔐 Anmeldung & Benutzer

Die Weboberfläche ist nur nach dem Login erreichbar. Ohne Sitzung leitet der Server auf `/login.html` um.

| 🔑 Thema | 📝 Details |
|---|---|
| **Start-Benutzer** | Beim allerersten Start wird `APP_USER` (Standard `admin`) als **Admin** angelegt |
| **Start-Passwort** | `APP_PASSWORD`; ist es leer, dient der Wert von `ADMIN_TOKEN` als Start-Passwort |
| **Weitere Benutzer** | 🛠️ *Verwaltung → Benutzer anlegen / Passwort setzen* (Name, Passwort ab 8 Zeichen, Rolle) |
| **Rollen** | `admin` darf die Verwaltung nutzen, `user` nur den Mailclient |
| **Sitzung** | HttpOnly-Cookie `hai_session`, SameSite=Lax, 7 Tage; `Secure` bei HTTPS bzw. `X-Forwarded-Proto: https` |
| **Passwörter** | PBKDF2-SHA256, 210.000 Iterationen, eigener Salt, gespeichert in `users.json` |
| **Schutz** | 5 Fehlversuche je IP → 5 Minuten Sperre (hinter Cloudflare zählt `CF-Connecting-IP`) |
| **Abmelden** | Button *⎋ Abmelden* oben rechts oder in den Einstellungen |
| **API-Tokens** | `TOKEN` und `ADMIN_TOKEN` funktionieren weiter als Header `x-token` für Skripte und Clients |

> ⚠️ Die Start-Zugangsdaten werden **nur beim ersten Start** angelegt. Spätere Änderungen von `APP_PASSWORD` oder `ADMIN_TOKEN` ändern das Passwort nicht mehr – setze es dann in der Verwaltung neu.
>
> 💡 Sitzungen liegen im Speicher: Nach einem Neustart des Containers müssen sich alle Benutzer neu anmelden.

---

## 🐳 Docker

Der Container hängt im **externen** Docker-Netzwerk `highfishNetwork`. Es muss vor dem Start existieren:

```bash
docker network create highfishNetwork   # nur falls noch nicht vorhanden
```

```bash
git clone https://github.com/jbkunama1/hAI.MailClient.git
cd hAI.MailClient
cp .env.example .env                    # Werte anpassen!
docker compose up -d --build
# 👉 http://localhost:8021  → Login-Seite
```

Oder direkt das fertige Image aus der GitHub Container Registry:

```bash
docker run -d --name mailclient -p 8021:8080 --network highfishNetwork \
  -e APP_USER=admin -e APP_PASSWORD=mein-starkes-passwort \
  -e TOKEN=mein-token -e ADMIN_TOKEN=mein-admin-token -e SECRET_KEY=langer-zufaelliger-string \
  -v mailclient-data:/data \
  ghcr.io/jbkunama1/hai.mailclient:latest
```

> 💡 Für **Portainer**: Stack aus diesem Repo (Git) anlegen und die Variablen aus `.env.example` unter *Environment variables* eintragen.

---

## ⚙️ Konfiguration

| 🔧 Variable | 📝 Standard | 💬 Bedeutung |
|---|---|---|
| `PORT` | `8021` | Host-Port (nur in `docker-compose.yml`) |
| `APP_USER` | `admin` | Start-Benutzer für die Login-Seite (nur beim ersten Start) |
| `APP_PASSWORD` | = `ADMIN_TOKEN` | Start-Passwort (nur beim ersten Start) |
| `TOKEN` | `demo` | API-Token für Skripte/Clients (Header `x-token`) |
| `ADMIN_TOKEN` | `admin` | Token für die Verwaltungs-API |
| `SECRET_KEY` | = `ADMIN_TOKEN` | Schlüssel zur AES-GCM-Verschlüsselung der Mail-Passwörter |
| `DATA_FILE` | `/data/db.json` | Speicherort der Daten |
| `USERS_FILE` | neben `db.json` | Benutzer und Passwort-Hashes |
| `MAIL_STATE` | neben `db.json` | Zugangsdaten & gemerkte UIDs |
| `SYNC_INTERVAL` | `5m` | Auto-Abruf (`off` schaltet ab, min. 30 s) |
| `BIND` | `:8080` | Listen-Adresse |

> ⚠️ **Ändere `TOKEN`, `ADMIN_TOKEN`, `SECRET_KEY` und das Start-Passwort vor dem Produktiveinsatz!** Ändert sich `SECRET_KEY`, müssen Mail-Passwörter neu hinterlegt werden.

---

## 📮 Konto einrichten

1. 🔐 Mit dem Start-Benutzer anmelden
2. 🛠️ **Verwaltung** öffnen (als Admin)
3. ➕ Konto hinzufügen (Name, E-Mail)
4. 🔑 Beim Konto auf **Zugang** klicken: Benutzername, **App-Passwort**, `imap.example.com:993`, `smtp.example.com:587`
5. ⟳ In der Toolbar **Abrufen** klicken

Ohne Zugangsdaten läuft ein Konto im 🧪 Demo-Modus (Senden legt nur unter *Gesendet* ab).

---

## 🔎 Suchoperatoren

| ⌨️ Eingabe | 🎯 Wirkung |
|---|---|
| `Bestellung` | Freitext in Absender, Betreff, Text, Anhängen |
| `"3D-Druck Halterung"` | exakte Phrase |
| `-Newsletter` | Begriff ausschließen |
| `from:etsy` · `to:team` | Absender / Empfänger |
| `subject:` · `betreff:` · `body:` | Betreff / Text |
| `is:unread` · `is:read` · `is:starred` | Status |
| `has:attachment` · `has:anhang` | nur mit Anhang |
| `after:2026-12-01` · `before:2026-12-08` | Zeitraum |

☑️ Die Checkbox **überall** durchsucht alle Konten und Ordner (ohne Papierkorb).

---

## 🔌 REST-API

Geschützte Routen akzeptieren die Login-Session (Cookie) **oder** den Header `x-token`.

| Methode | Pfad | Zweck |
|---|---|---|
| `GET` | `/health` | 💚 Health (ohne Auth) |
| `POST` | `/api/login` | 🔐 Anmelden (`username`, `password`) → setzt Cookie |
| `POST` | `/api/logout` | ⎋ Abmelden |
| `GET` | `/api/me` | 👤 Aktueller Benutzer und Rolle |
| `GET` | `/api/accounts` | 👥 Konten |
| `GET` | `/api/messages?account=&folder=&q=&all=` | 📬 Nachrichten / Suche |
| `GET` | `/api/counts?account=` | 🔢 Ungelesen pro Ordner |
| `POST` | `/api/messages/send` | 📤 Senden / Entwurf |
| `POST` | `/api/messages/bulk` | ☑️ Sammelaktion |
| `POST` `DELETE` | `/api/messages/{id}` | ✏️ Flags ändern / löschen |
| `POST` | `/api/sync?account=` | ⟳ IMAP-Abruf |
| `GET` `PUT` | `/api/settings` | 🎨 Theme, Dichte, Signatur |
| `POST` `DELETE` | `/api/admin/accounts[/{id}]` | 🛠️ Konten (Admin) |
| `POST` | `/api/admin/accounts/{id}/credentials` | 🔑 Zugangsdaten (Admin) |
| `GET` `POST` | `/api/admin/users` | 👤 Benutzer auflisten / anlegen / Passwort setzen (Admin) |
| `DELETE` | `/api/admin/users/{name}` | 🗑️ Benutzer löschen (Admin) |
| `GET` | `/api/admin/stats` | 📊 Statistik (Admin) |
| `POST` | `/api/admin/reset` | 🧹 Demo-Reset (Admin) |

---

## 🧑‍💻 Entwicklung

```bash
cd web && npm install && npx tsc --outDir ../static   # 🟦 TypeScript bauen
cd .. && go mod tidy
DATA_FILE=./db.json go run .                          # 🐹 Server starten
```

```text
📦 hAI.MailClient
├── main.go          # 🐹 HTTP-Server, Store, REST-Routen
├── auth.go          # 🔐 Login, Sessions, Benutzerverwaltung (PBKDF2)
├── mail.go          # 📥📤 IMAP-Abruf, SMTP-Versand, AES-GCM
├── search.go        # 🔎 Suchoperatoren
├── static/          # 🎨 index.html, login.html, style.css (+ app.js beim Build)
├── web/src/app.ts   # 🟦 TypeScript-Frontend
├── docs/            # 🌐 GitHub-Pages-Landingpage
├── Dockerfile       # 🐳 Multi-Stage: Node → Go → Alpine
└── .github/workflows/  # 🚀 docker.yml (ghcr.io) · 🐷 trufflehog.yml (Secret-Scan)
```

---

## 🗺️ Roadmap

- [x] 🔐 Login-Seite mit Benutzerverwaltung
- [ ] 💾 Sitzungen persistent speichern
- [ ] 🔑 Passwort selbst ändern, 2FA
- [ ] 🔄 Flags/Löschen zurück zum IMAP-Server spiegeln
- [ ] 📁 Weitere IMAP-Ordner (Gesendet, Archiv)
- [ ] 📎 Anhänge herunterladen & senden
- [ ] 🌐 HTML-Mails mit Sanitizing
- [ ] 🧵 Konversationsansicht

---

## ⚠️ Hinweis

Der Stand ist ein **Prototyp**. Nutze zum Testen ein Testpostfach und **App-Passwörter**. Betreibe den Dienst hinter einem Reverse-Proxy mit HTTPS (z. B. Nginx Proxy Manager, Traefik oder Cloudflare), damit das Session-Cookie als `Secure` gesetzt wird.

## 📄 Lizenz

[MIT](LICENSE) © 2026 Daniel Lienhard 💙
