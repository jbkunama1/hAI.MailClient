<div align="center">

# ✉️ hAI.MailClient

### 🌈 Self-hosted Webmail – *Thunderbird-Logik im Outlook-Look*

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg?style=for-the-badge&logo=opensourceinitiative&logoColor=white)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.23-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![TypeScript](https://img.shields.io/badge/TypeScript-5.x-3178C6?style=for-the-badge&logo=typescript&logoColor=white)](https://www.typescriptlang.org/)
[![Docker](https://img.shields.io/badge/Docker-ready-2496ED?style=for-the-badge&logo=docker&logoColor=white)](https://www.docker.com/)
[![GHCR](https://img.shields.io/badge/ghcr.io-image-8A2BE2?style=for-the-badge&logo=github&logoColor=white)](https://github.com/jbkunama1/hAI.MailClient/pkgs/container/hai.mailclient)
[![Build](https://img.shields.io/github/actions/workflow/status/jbkunama1/hAI.MailClient/docker.yml?style=for-the-badge&logo=githubactions&logoColor=white&label=build)](https://github.com/jbkunama1/hAI.MailClient/actions)
[![Stars](https://img.shields.io/github/stars/jbkunama1/hAI.MailClient?style=for-the-badge&logo=github&color=FFB000)](https://github.com/jbkunama1/hAI.MailClient/stargazers)
[![Platform](https://img.shields.io/badge/arch-amd64%20%7C%20arm64-FF6F61?style=for-the-badge&logo=linux&logoColor=white)](#-docker)
[![Made in Germany](https://img.shields.io/badge/Made%20with%20%E2%9D%A4%EF%B8%8F%20in-Baden--W%C3%BCrttemberg-DD0000?style=for-the-badge)](https://github.com/jbkunama1)

**🪶 Ein Binary · 🐳 Ein Container · 🔒 Deine Daten**

</div>

---

## ✨ Features

| | Funktion | Beschreibung |
|---|---|---|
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
| 🛠️ | **Verwaltung** | Konten anlegen/löschen, Zugangsdaten, Statistik, Demo-Reset |
| 📱 | **Mobil** | Responsive Zwei-Ansichten-Layout unter 800 px |
| ❤️‍🩹 | **Observability** | `/health`-Endpoint & Docker-Healthcheck |

---

## 🏗️ Architektur

```mermaid
flowchart LR
    B["🌐 Browser<br/>TypeScript UI"] -- "REST + x-token" --> G["🐹 Go Server<br/>net/http"]
    G --> J[("💾 db.json")]
    G --> S[("🔐 mail-state.json<br/>AES-GCM")]
    G -- "IMAP 993/143" --> I["📥 Mailserver"]
    G -- "SMTP 587/465" --> M["📤 Mailserver"]
    style B fill:#3178C6,color:#fff
    style G fill:#00ADD8,color:#fff
    style J fill:#FFB000,color:#000
    style S fill:#8A2BE2,color:#fff
    style I fill:#2ea44f,color:#fff
    style M fill:#e36209,color:#fff
```

```text
┌──────────────────────────────────────────────────────────────┐
│ ✉ WebMail        [ 🔎 from:anna is:unread ]  ⚙ 🛠           │
├──────────────────────────────────────────────────────────────┤
│ ✎ Neu  ⟳ Abrufen  ↩  ↪  🗑  ★  ●             ☑ Alle         │
├───────────┬─────────────────────┬────────────────────────────┤
│ 📥 Inbox 3│ ☐ Etsy      07.12.  │ Neue Bestellung #4711      │
│ 📝 Draft  │ ☐ Portainer 07.12.  │ ● Etsy <transaction@…>     │
│ 📤 Sent   │ ☐ Schule    06.12.  │ 1x 3D-Druck Halterung …    │
│ ★ Starred │                     │ 📎 rechnung-4711.pdf       │
│ 🗑 Trash  │                     │                            │
└───────────┴─────────────────────┴────────────────────────────┘
```

---

## 🐳 Docker

```bash
git clone https://github.com/jbkunama1/hAI.MailClient.git
cd hAI.MailClient
docker compose up -d --build
# 👉 http://localhost:8087
```

Oder direkt das fertige Image aus der GitHub Container Registry:

```bash
docker run -d --name mailclient -p 8087:8080 \
  -e TOKEN=mein-token -e ADMIN_TOKEN=mein-admin-token -e SECRET_KEY=langer-zufaelliger-string \
  -v mailclient-data:/data \
  ghcr.io/jbkunama1/hai.mailclient:latest
```

> 💡 Für **Portainer**: Stack aus diesem Repo oder `docker-compose.yml` in den Web-Editor einfügen.

---

## ⚙️ Konfiguration

| 🔧 Variable | 📝 Standard | 💬 Bedeutung |
|---|---|---|
| `TOKEN` | `demo` | Zugangstoken für die Weboberfläche |
| `ADMIN_TOKEN` | `admin` | Token für die Verwaltung |
| `SECRET_KEY` | = `ADMIN_TOKEN` | Schlüssel zur AES-GCM-Verschlüsselung der Mail-Passwörter |
| `DATA_FILE` | `/data/db.json` | Speicherort der Daten |
| `MAIL_STATE` | neben `db.json` | Zugangsdaten & gemerkte UIDs |
| `SYNC_INTERVAL` | `5m` | Auto-Abruf (`off` schaltet ab, min. 30 s) |
| `BIND` | `:8080` | Listen-Adresse |

> ⚠️ **Ändere `TOKEN`, `ADMIN_TOKEN` und `SECRET_KEY` vor dem Produktiveinsatz!** Ändert sich `SECRET_KEY`, müssen Passwörter neu hinterlegt werden.

---

## 📮 Konto einrichten

1. 🛠️ **Verwaltung** öffnen (Admin-Token)
2. ➕ Konto hinzufügen (Name, E-Mail)
3. 🔑 Beim Konto auf **Zugang** klicken: Benutzername, **App-Passwort**, `imap.example.com:993`, `smtp.example.com:587`
4. ⟳ In der Toolbar **Abrufen** klicken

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

Alle Routen erwarten den Header `x-token`.

| Methode | Pfad | Zweck |
|---|---|---|
| `GET` | `/health` | 💚 Health (ohne Auth) |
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
├── mail.go          # 📥📤 IMAP-Abruf, SMTP-Versand, AES-GCM
├── search.go        # 🔎 Suchoperatoren
├── static/          # 🎨 index.html, style.css (+ app.js beim Build)
├── web/src/app.ts   # 🟦 TypeScript-Frontend
├── Dockerfile       # 🐳 Multi-Stage: Node → Go → Alpine
└── .github/workflows/docker.yml  # 🚀 Build & Push nach ghcr.io
```

---

## 🗺️ Roadmap

- [ ] 🔄 Flags/Löschen zurück zum IMAP-Server spiegeln
- [ ] 📁 Weitere IMAP-Ordner (Gesendet, Archiv)
- [ ] 📎 Anhänge herunterladen & senden
- [ ] 🌐 HTML-Mails mit Sanitizing
- [ ] 🧵 Konversationsansicht
- [ ] 🔐 Benutzerverwaltung mit Login statt Tokens

---

## ⚠️ Hinweis

Der Stand ist ein **Prototyp**. Nutze zum Testen ein Testpostfach und **App-Passwörter**. Betreibe den Dienst hinter einem Reverse-Proxy mit HTTPS (z. B. Nginx Proxy Manager, Traefik oder Cloudflare).

## 📄 Lizenz

[MIT](LICENSE) © 2026 Daniel Lienhard 💙
