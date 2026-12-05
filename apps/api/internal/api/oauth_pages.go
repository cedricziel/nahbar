package api

import (
	"bytes"
	"html/template"
	"net/http"
)

// The authorization pages are server-rendered German HTML without JavaScript.
// Their only style is one nonce-protected <style> element, so the page's
// Content-Security-Policy can stay at default-src 'none'.
var authPages = template.Must(template.New("auth").Parse(`
{{define "head"}}<!doctype html>
<html lang="de"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="robots" content="noindex">
<title>{{.Title}} – Nahbar</title>
<style nonce="{{.Nonce}}">
:root{color-scheme:light dark;font-family:system-ui,-apple-system,"Segoe UI",sans-serif}
body{margin:0;padding:1rem;display:flex;justify-content:center;background:Canvas;color:CanvasText}
main{width:100%;max-width:28rem;margin-top:3rem}
h1{font-size:1.4rem;margin:0 0 1rem}
label{display:block;margin:.8rem 0 .2rem;font-weight:600}
input[type=email],input[type=password]{width:100%;box-sizing:border-box;padding:.6rem;font:inherit;border:1px solid GrayText;border-radius:.4rem}
.actions{display:flex;gap:.6rem;flex-wrap:wrap;margin-top:1.2rem}
button{font:inherit;padding:.6rem 1.1rem;border-radius:.4rem;border:1px solid GrayText;background:ButtonFace;color:ButtonText;cursor:pointer}
button.primary{background:#0b5cad;color:#fff;border-color:#0b5cad}
.error{border-left:4px solid #b3261e;padding:.4rem .8rem;margin:1rem 0}
.note{border-left:4px solid #b26a00;padding:.4rem .8rem;margin:1rem 0}
small{color:GrayText}
</style></head><body><main>{{end}}
{{define "foot"}}</main></body></html>{{end}}

{{define "login"}}{{template "head" .}}
<h1>Bei Nahbar anmelden</h1>
<p><strong>{{.ClientName}}</strong> möchte sich mit deinem Nahbar-Zugang verbinden. Melde dich an, um zu prüfen und zu entscheiden.</p>
<p class="note">Der Name wurde von der Anwendung selbst angegeben und ist <strong>nicht geprüft</strong>. Nach deiner Entscheidung geht es weiter an <strong>{{.RedirectHost}}</strong>.</p>
{{if .Error}}<p class="error" role="alert">{{.Error}}</p>{{end}}
<form method="post" action="{{.LoginAction}}">
<input type="hidden" name="step" value="login">
<input type="hidden" name="csrf" value="{{.CSRF}}">
<label for="email">E-Mail-Adresse</label>
<input id="email" name="email" type="email" autocomplete="username" required value="{{.Email}}">
<label for="password">Passwort</label>
<input id="password" name="password" type="password" autocomplete="current-password" required>
<div class="actions"><button class="primary" type="submit">Weiter</button></div>
</form>
{{template "foot" .}}{{end}}

{{define "consent"}}{{template "head" .}}
<h1>Zugriff auf Nahbar erlauben?</h1>
<p><strong>{{.ClientName}}</strong> möchte sich mit deinem Nahbar-Zugang verbinden.</p>
<p class="note">Der Name wurde von der Anwendung selbst angegeben und ist <strong>nicht geprüft</strong>. Nach deiner Entscheidung geht es weiter an <strong>{{.RedirectHost}}</strong>.</p>
<p>Die Anwendung handelt mit deiner Rolle (<strong>{{.RoleLabel}}</strong>) im Mandanten <strong>{{.TenantName}}</strong>. Sie kann alles, was die Nahbar-Werkzeuge für deine Rolle erlauben, auch Daten ändern, und sieht personenbezogene Daten dieses Mandanten.</p>
<p><small>Angemeldet als {{.UserName}} ({{.Email}}). Du kannst den Zugriff jederzeit in Nahbar unter „Assistent“ im Bereich „MCP-Zugang“ widerrufen.</small></p>
<form method="post" action="/oauth/authorize">
<input type="hidden" name="step" value="consent">
<input type="hidden" name="csrf" value="{{.CSRF}}">
<input type="hidden" name="ticket" value="{{.Ticket}}">
<div class="actions">
<button class="primary" type="submit" name="decision" value="allow">Zugriff erlauben</button>
<button type="submit" name="decision" value="deny">Abbrechen</button>
</div>
</form>
{{template "foot" .}}{{end}}

{{define "error"}}{{template "head" .}}
<h1>{{.Title}}</h1>
<p class="error" role="alert">{{.Error}}</p>
<p><small>Schließe dieses Fenster und starte die Verbindung in der Anwendung erneut.</small></p>
{{template "foot" .}}{{end}}
`))

// pageData is the union of what the three pages show; each uses a subset.
type pageData struct {
	Title, Nonce, Error, CSRF              string
	ClientName, RedirectHost               string
	Email, UserName, TenantName, RoleLabel string
	Ticket                                 string
	// LoginAction is the login form's target: the authorization request as its
	// query, so it is validated again on submission. Built from the request's
	// own URL, always under /oauth/authorize.
	LoginAction template.URL
}

// renderAuthPage writes a page with its own strict CSP. formOrigin is the
// origin a form may navigate to besides this server; only the consent page
// needs one, because Chrome applies form-action to the redirect that follows
// a submission, and that redirect goes to the client's callback.
func renderAuthPage(w http.ResponseWriter, status int, name, formOrigin string, data pageData) {
	nonce, err := randomURLToken(16)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	data.Nonce = nonce

	var buf bytes.Buffer
	if err := authPages.ExecuteTemplate(&buf, name, data); err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	formAction := "'self'"
	if formOrigin != "" {
		formAction += " " + formOrigin
	}
	h := w.Header()
	h.Set("Content-Security-Policy", "default-src 'none'; style-src 'nonce-"+data.Nonce+"'; form-action "+formAction+"; base-uri 'none'; frame-ancestors 'none'")
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	h.Set("Pragma", "no-cache")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	w.WriteHeader(status)
	_, _ = w.Write(buf.Bytes())
}

func renderAuthError(w http.ResponseWriter, status int, message string) {
	renderAuthPage(w, status, "error", "", pageData{Title: "Verbindung nicht möglich", Error: message})
}

var roleLabelsDE = map[string]string{
	"office": "Büro", "pdl": "Pflegedienstleitung", "teamlead": "Teamleitung",
	"field": "Betreuungskraft", "client": "Kundin/Kunde",
}

func roleLabel(role string) string {
	if label, ok := roleLabelsDE[role]; ok {
		return label
	}
	return role
}
