# Hive deployment

Ziel: Docker Compose auf TrueNAS Scale, erreichbar über Pangolin unter
`https://nahbar.58lab.org`.

## Einmalig

1. Dataset auf Hive anlegen, z. B. `/mnt/hive/apps/matthias`.
2. `.env` aus `.env.example` kopieren und echte Werte setzen:
   `POSTGRES_PASSWORD`, `JWT_SECRET` (mindestens 32 Zeichen), `APP_DB_PASSWORD`
   (Passwort der DB-Rolle `matthias_app`, nur Buchstaben und Ziffern, z. B.
   `openssl rand -hex 24`; der Dienst `migrate` setzt es bei jedem Deploy) und
   `CORS_ORIGINS`. `SEED_DEMO` bleibt `false`: nur mit `true` legt der Seed die
   Demo-Mandanten mit dem öffentlichen Passwort `demo1234` an.
3. Pangolin-Ressource anlegen:
   - Domain: `nahbar.58lab.org`
   - Ziel: `http://<hive-lan-ip>:8088`
   - Die App bringt ihre eigene Anmeldung mit; Pangolin-SSO kann aus bleiben.
     Wenn SSO an bleibt, muss die App trotzdem erreichbar sein (Healthcheck).
4. `TRUSTED_PROXY_CIDR` in `.env` auf die Adresse setzen, mit der Pangolin (newt)
   nginx erreicht (siehe `docker compose logs web` bzw. die Quelladresse im
   Zugriffslog; möglichst eine einzelne Adresse, kein ganzes LAN). Nur dieser
   Peer darf die Client-Adresse über `X-Forwarded-For` setzen; alle anderen
   Peers, auch LAN-Hosts auf Port 8088, gelten mit ihrer TCP-Adresse. Ohne die
   Einstellung vertraut nginx niemandem, und IP-gebundene API-Schlüssel sehen
   die Adresse des Proxys. Läuft der Proxy auf Hive selbst, kann
   `WEB_BIND_ADDRESS=127.0.0.1` den Port zusätzlich vom LAN abschirmen.
   Prüfen: `deploy/hive/test/nginx-trust.sh`.
5. DNS für `nahbar.58lab.org` auf Pangolin zeigen lassen.

## Deploy

```bash
HIVE_HOST=hive HIVE_DEST=/mnt/hive/apps/matthias ./deploy/hive/deploy.sh
```

Das Skript baut API und Flutter-Web lokal, synchronisiert nach Hive, startet
Postgres, Migration, Seed und API und prüft `/healthz`.

## Rollback

Die Datenbank liegt im Volume `pgdata`. Vor einem riskanten Deploy:

```bash
ssh hive "cd /mnt/hive/apps/matthias && docker compose exec -T postgres \
  pg_dump -U matthias matthias | gzip > backup-$(date +%F-%H%M).sql.gz"
```

Bei einem Fehler: vorherigen Commit auschecken und erneut deployen. Migrationen
sind additiv; ein Rollback der Anwendung ist ohne Datenverlust möglich, solange
keine neue Migration produktiv genutzt wurde.

## Aufbewahrung von Standortdaten

Die API löscht täglich (und beim Start) die Rohstandortdaten, die älter als
`RETENTION_LOCATION_DAYS` Tage sind (Standard 90, `0` schaltet den Job aus):
Check-in-/Check-out-Position und Genauigkeit der Einsätze sowie die
Koordinaten der Fahrten. Deren Bezeichnungen (Kundenname, Privatanschrift)
ersetzt er durch „Wohnung“, „Büro“ oder „Kunde“, solange die Fahrt nicht zu
einer eingereichten oder genehmigten Abrechnung gehört. Zeiten, Preise, Distanzen, Beträge, Abrechnungen und
Rechnungen bleiben. Der Job läuft mit der App-Rolle, je Mandant in einer
eigenen Transaktion mit gesetztem Mandantenkontext, sodass Row-Level-Security
gilt. Ein zweiter Lauf ändert nichts. Manuell:

```bash
ssh hive "cd /mnt/hive/apps/matthias && docker compose exec -T api /app/retention"
```

## Health

- `GET /healthz` – Prozess läuft
- `GET /readyz` – Datenbank erreichbar
- Logs: `docker compose logs -f api`
