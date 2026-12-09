interface Account { id: string; name: string; email: string; imap_host: string; smtp_host: string }
interface Msg {
  id: number; account: string; folder: string; from: string; to: string; subject: string;
  body: string; date: number; unread: boolean; starred: boolean; attachments: string[];
}
interface Settings { theme: string; density: string; signature: string }
interface Stats {
  version: string; total: number;
  accounts: { id: string; email: string; messages: number; unread: number }[];
}
interface UserRow { name: string; role: string }
interface Me { name: string; role: string }

const $ = <T extends HTMLElement = HTMLElement>(s: string): T => document.querySelector(s) as T;
const ESC: Record<string, string> = { "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" };
const esc = (s: string): string => s.replace(/[&<>"]/g, (c) => ESC[c]);
const nm = (x: string): string => x.replace(/<.*>/, "").trim() || x;
const addr = (x: string): string => { const m = x.match(/<(.*)>/); return m ? m[1] : x; };
const fd = (d: number): string => new Date(d * 1000).toLocaleDateString("de-DE", { day: "2-digit", month: "2-digit" });

const FOLDERS: [string, string][] = [
  ["inbox", "📥 Posteingang"], ["drafts", "📝 Entwürfe"], ["sent", "📤 Gesendet"],
  ["starred", "★ Markiert"], ["trash", "🗑 Papierkorb"],
];

const token = "";

let me: Me = { name: "", role: "user" };
let accs: Account[] = [];
let acc = "";
let folder = "inbox";
let msgs: Msg[] = [];
let sel: number | null = null;
let replace = 0;
let counts: Record<string, number> = {};
let S: Settings = { theme: "outlook", density: "comfortable", signature: "" };
const chk = new Set<number>();

async function api<T>(path: string, method = "GET", body?: unknown, tok: string = token): Promise<T | null> {
  const headers: Record<string, string> = { "content-type": "application/json" };
  if (tok) headers["x-token"] = tok;
  const r = await fetch("/api" + path, {
    method,
    headers,
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  if (r.status === 401) {
    if (tok === token) { location.href = "/login.html"; }
    else { alert("Token ungültig"); localStorage.removeItem("adm"); }
    return null;
  }
  if (!r.ok) { alert("Fehler " + r.status + ": " + (await r.text())); return null; }
  if (r.status === 204) return {} as T;
  return (await r.json()) as T;
}

async function admApi<T>(path: string, method = "GET", body?: unknown): Promise<T | null> {
  if (me.role === "admin") return api<T>(path, method, body);
  const t = localStorage.getItem("adm") || prompt("Admin-Token:") || "";
  if (!t) return null;
  const r = await api<T>(path, method, body, t);
  if (r !== null) localStorage.setItem("adm", t);
  return r;
}

function applyTheme(): void {
  document.body.dataset.theme = S.theme;
  document.body.dataset.density = S.density;
}

async function init(): Promise<void> {
  const m = await api<Me>("/me");
  if (!m) return;
  me = m;
  $("#me").textContent = "👤 " + me.name + (me.role === "admin" ? " (Admin)" : "");
  const a = await api<Account[]>("/accounts");
  const s = await api<Settings>("/settings");
  if (!a || !s) return;
  accs = a; S = s;
  if (!accs.some((x) => x.id === acc)) acc = accs.length ? accs[0].id : "";
  applyTheme();
  await refresh();
}

async function refresh(): Promise<void> {
  const q = encodeURIComponent($<HTMLInputElement>("#q").value);
  const [m, c] = await Promise.all([
    api<Msg[]>(`/messages?account=${acc}&folder=${folder}&q=${q}&all=${$<HTMLInputElement>("#qall").checked ? 1 : 0}`),
    api<Record<string, number>>(`/counts?account=${acc}`),
  ]);
  msgs = m || []; counts = c || {};
  render();
}

function render(): void {
  $("#nav").innerHTML =
    `<select id="accsel">${accs.map((a) => `<option value="${a.id}" ${a.id === acc ? "selected" : ""}>${esc(a.name)} – ${esc(a.email)}</option>`).join("")}</select>` +
    FOLDERS.map(([k, l]) => `<div data-folder="${k}" class="${k === folder ? "a" : ""}"><span>${l}</span><span>${counts[k] || ""}</span></div>`).join("");

  $("#list").innerHTML = msgs.map((m) => {
    const who = folder === "sent" || folder === "drafts" ? m.to : m.from;
    return `<div class="m ${m.unread ? "u" : ""} ${m.id === sel ? "a" : ""}">
      <input type="checkbox" data-chk="${m.id}" ${chk.has(m.id) ? "checked" : ""}>
      <div class="c" data-open="${m.id}">
        <div class="r"><span class="f">${esc(nm(who))}</span><span class="d">${fd(m.date)}</span></div>
        <div class="s">${m.starred ? "★ " : ""}${m.attachments.length ? "📎 " : ""}${hl(m.subject)}</div>
        <div class="p">${hl(m.body.replace(/\n/g, " "))}</div>
      </div></div>`;
  }).join("") || '<div class="empty">Leer</div>';

  const m = msgs.find((x) => x.id === sel);
  $("#read").innerHTML = m
    ? `<h2>${esc(m.subject)}</h2><div class="hd"><span class="av">${esc(nm(m.from).charAt(0) || "?")}</span>
       <div><b>${esc(nm(m.from))}</b><br><small>An: ${esc(m.to)} · ${new Date(m.date * 1000).toLocaleString("de-DE")}</small></div></div>
       ${m.attachments.map((a) => `<span class="att">📎 ${esc(a)}</span>`).join("")}
       <div style="white-space:pre-wrap;margin-top:10px">${hl(m.body)}</div>`
    : '<div class="empty">Keine Nachricht ausgewählt</div>';
  $("#mn").classList.toggle("rd", m !== undefined && innerWidth <= 800);
}

function hl(text: string): string {
  const q = $<HTMLInputElement>("#q").value;
  const words = (q.match(/"[^"]+"|[^\s"]+/g) || [])
    .filter((w) => !/^-/.test(w) && !/^(from|to|subject|betreff|body|is|has|before|after):/i.test(w))
    .map((w) => w.replace(/"/g, "").toLowerCase())
    .filter((w) => w.length > 1);
  let out = esc(text);
  for (const w of words) {
    const re = new RegExp("(" + esc(w).replace(/[.*+?^${}()|[\]\\]/g, "\\$&") + ")(?![^<]*>)", "gi");
    out = out.replace(re, "<mark>$1</mark>");
  }
  return out;
}

async function openMsg(id: number): Promise<void> {
  sel = id;
  const m = msgs.find((x) => x.id === id);
  if (m && m.unread) {
    m.unread = false;
    await api(`/messages/${id}`, "POST", { unread: false });
    counts = (await api<Record<string, number>>(`/counts?account=${acc}`)) || counts;
  }
  render();
}

function openCompose(to = "", subject = "", body = "", repl = 0): void {
  replace = repl;
  $("#cf").innerHTML = accs.map((a) => `<option value="${a.id}" ${a.id === acc ? "selected" : ""}>${esc(a.email)}</option>`).join("");
  $<HTMLInputElement>("#to").value = to;
  $<HTMLInputElement>("#su").value = subject;
  const ta = $<HTMLTextAreaElement>("#bo");
  ta.value = repl ? body : body + "\n\n" + S.signature;
  $("#dc").classList.add("on");
  ta.setSelectionRange(0, 0);
  ta.focus();
}

async function sendMail(draft: boolean): Promise<void> {
  const to = $<HTMLInputElement>("#to").value;
  if (!draft && !to) { alert("Empfänger fehlt"); return; }
  await api("/messages/send", "POST", {
    Account: $<HTMLSelectElement>("#cf").value, To: to, Subject: $<HTMLInputElement>("#su").value,
    Body: $<HTMLTextAreaElement>("#bo").value, Draft: draft, Replace: replace,
  });
  closeAll();
  folder = draft ? "drafts" : "sent";
  sel = null;
  await refresh();
}

function closeAll(): void { document.querySelectorAll(".ov").forEach((o) => o.classList.remove("on")); }

async function bulk(action: string): Promise<void> {
  if (!chk.size) return;
  await api("/messages/bulk", "POST", { ids: [...chk], action });
  chk.clear(); sel = null;
  await refresh();
}

async function single(action: string): Promise<void> {
  const m = msgs.find((x) => x.id === sel);
  if (!m) return;
  if (action === "trash") { await api(`/messages/${m.id}`, "DELETE"); sel = null; }
  else if (action === "star") await api(`/messages/${m.id}`, "POST", { starred: !m.starred });
  else if (action === "unread") await api(`/messages/${m.id}`, "POST", { unread: true });
  else if (action === "reply") return openCompose(addr(m.from), "Re: " + m.subject, "\n\n> " + m.body.replace(/\n/g, "\n> "));
  else if (action === "fwd") return openCompose("", "Fwd: " + m.subject, "\n\n" + m.body);
  else if (action === "edit" && m.folder === "drafts") return openCompose(m.to, m.subject, m.body, m.id);
  await refresh();
}

async function openAdmin(): Promise<void> {
  const st = await admApi<Stats>("/admin/stats");
  if (!st) return;
  const us = (await admApi<UserRow[]>("/admin/users")) || [];
  $("#ab").innerHTML = `<small>v${esc(st.version)} · ${st.total} Nachrichten</small><table>
    <tr><th>ID</th><th>E-Mail</th><th>Mails</th><th>Ungelesen</th><th></th></tr>
    ${st.accounts.map((a) => `<tr><td>${a.id}</td><td>${esc(a.email)}</td><td>${a.messages}</td><td>${a.unread}</td>
    <td><button data-act="creds" data-id="${a.id}">Zugang</button> <button data-act="del-acc" data-id="${a.id}">Löschen</button></td></tr>`).join("")}</table>`;
  $("#ub").innerHTML = `<table><tr><th>Benutzer</th><th>Rolle</th><th></th></tr>
    ${us.map((u) => `<tr><td>${esc(u.name)}</td><td>${esc(u.role)}</td>
    <td><button data-act="del-user" data-id="${esc(u.name)}">Löschen</button></td></tr>`).join("")}</table>`;
  $("#da").classList.add("on");
}

async function reloadAccounts(): Promise<void> {
  accs = (await api<Account[]>("/accounts")) || accs;
  if (!accs.some((x) => x.id === acc)) acc = accs.length ? accs[0].id : "";
  await refresh();
}

async function action(act: string, el: HTMLElement): Promise<void> {
  switch (act) {
    case "compose": openCompose(); break;
    case "reply": case "fwd": case "edit": case "trash": case "star": case "unread": await single(act); break;
    case "back": sel = null; render(); break;
    case "selall": msgs.forEach((m) => chk.add(m.id)); render(); break;
    case "bulk-read": await bulk("read"); break;
    case "bulk-trash": await bulk("trash"); break;
    case "send": await sendMail(false); break;
    case "draft": await sendMail(true); break;
    case "close": closeAll(); break;
    case "settings":
      $<HTMLSelectElement>("#st").value = S.theme;
      $<HTMLSelectElement>("#sd").value = S.density;
      $<HTMLTextAreaElement>("#ss").value = S.signature;
      $("#ds").classList.add("on"); break;
    case "save-settings":
      S = { theme: $<HTMLSelectElement>("#st").value, density: $<HTMLSelectElement>("#sd").value, signature: $<HTMLTextAreaElement>("#ss").value };
      await api("/settings", "PUT", S); applyTheme(); closeAll(); break;
    case "logout":
      await fetch("/api/logout", { method: "POST" });
      localStorage.clear();
      location.href = "/login.html";
      break;
    case "admin": await openAdmin(); break;
    case "add-user": {
      const name = $<HTMLInputElement>("#un").value;
      const password = $<HTMLInputElement>("#up").value;
      const role = $<HTMLSelectElement>("#ur").value;
      const r = await admApi("/admin/users", "POST", { name, password, role });
      if (r) { $<HTMLInputElement>("#un").value = ""; $<HTMLInputElement>("#up").value = ""; await openAdmin(); }
      break;
    }
    case "del-user":
      if (confirm(`Benutzer "${el.dataset.id}" löschen?`)) { await admApi(`/admin/users/${encodeURIComponent(el.dataset.id || "")}`, "DELETE"); await openAdmin(); }
      break;
    case "add-acc":
      await admApi("/admin/accounts", "POST", {
        name: $<HTMLInputElement>("#an").value, email: $<HTMLInputElement>("#ae").value,
        imap_host: $<HTMLInputElement>("#ai").value, smtp_host: $<HTMLInputElement>("#as").value,
      });
      await reloadAccounts(); await openAdmin(); break;
    case "del-acc":
      if (confirm("Konto samt Mails löschen?")) { await admApi(`/admin/accounts/${el.dataset.id}`, "DELETE"); await reloadAccounts(); await openAdmin(); }
      break;
    case "creds": {
      const username = prompt("IMAP/SMTP-Benutzername:") || "";
      const password = prompt("Passwort (App-Passwort empfohlen):") || "";
      const imap = prompt("IMAP-Host (host:993):") || "";
      const smtp = prompt("SMTP-Host (host:587 oder host:465):") || "";
      await admApi(`/admin/accounts/${el.dataset.id}/credentials`, "POST", { username, password, imap_host: imap, smtp_host: smtp });
      break;
    }
    case "sync": {
      const r = await api<{ new: number }>(`/sync?account=${acc}`, "POST");
      if (r) alert(`${r.new} neue Nachricht(en)`);
      await refresh(); break;
    }
    case "reset":
      if (confirm("Alles auf Demo-Daten zurücksetzen?")) { await admApi("/admin/reset", "POST"); closeAll(); await init(); }
      break;
  }
}

document.addEventListener("click", (e: MouseEvent) => {
  const t = e.target as HTMLElement;
  const el = t.closest<HTMLElement>("[data-act],[data-open],[data-folder]");
  if (!el) return;
  if (el.dataset.act) void action(el.dataset.act, el);
  else if (el.dataset.open) void openMsg(Number(el.dataset.open));
  else if (el.dataset.folder) { folder = el.dataset.folder; sel = null; chk.clear(); void refresh(); }
});

document.addEventListener("change", (e: Event) => {
  const t = e.target as HTMLInputElement;
  if (t.dataset.chk) { const id = Number(t.dataset.chk); if (t.checked) chk.add(id); else chk.delete(id); }
  else if (t.id === "accsel") { acc = t.value; sel = null; chk.clear(); void refresh(); }
});

let qTimer: number | undefined;
$<HTMLInputElement>("#q").addEventListener("input", () => {
  window.clearTimeout(qTimer);
  qTimer = window.setTimeout(() => void refresh(), 250);
});
$<HTMLInputElement>("#qall").addEventListener("change", () => void refresh());
window.addEventListener("resize", render);

document.addEventListener("keydown", (e: KeyboardEvent) => {
  const tag = (e.target as HTMLElement).tagName;
  if (/INPUT|TEXTAREA|SELECT/.test(tag)) { if (e.key === "Escape") closeAll(); return; }
  const i = msgs.findIndex((m) => m.id === sel);
  switch (e.key) {
    case "j": if (msgs[i + 1]) void openMsg(msgs[i + 1].id); break;
    case "k": if (i > 0) void openMsg(msgs[i - 1].id); break;
    case "c": openCompose(); break;
    case "r": void single("reply"); break;
    case "f": void single("fwd"); break;
    case "s": void single("star"); break;
    case "u": void single("unread"); break;
    case "#": case "Delete": void single("trash"); break;
    case "/": e.preventDefault(); $("#q").focus(); break;
  }
});

void init();
