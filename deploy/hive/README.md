# Hive deployment

Ziel: Docker Compose auf TrueNAS Scale, erreichbar über Pangolin unter
`https://mcsoft.58lab.org`.

## Einmalig

1. Dataset auf Hive anlegen, z. B. `/mnt/tank/apps/matthias`.
2. `.env` aus `.env.example` kopieren und echte Werte setzen:
   `POSTGRES_PASSWORD`, `JWT_SECRET` (mindestens 32 Zeichen), `CORS_ORIGINS`.
3. Pangolin-Ressource anlegen:
   - Domain: `mcsoft.58lab.org`
   - Ziel: `http://<hive-lan-ip>:8088`
   - Die App bringt ihre eigene Anmeldung mit; Pangolin-SSO kann aus bleiben.
     Wenn SSO an bleibt, muss die App trotzdem erreichbar sein (Healthcheck).
4. DNS für `mcsoft.58lab.org` auf Pangolin zeigen lassen.

## Deploy

```bash
HIVE_HOST=hive HIVE_DEST=/mnt/tank/apps/matthias ./deploy/hive/deploy.sh
```

Das Skript baut API und Flutter-Web lokal, synchronisiert nach Hive, startet
Postgres, Migration, Seed und API und prüft `/healthz`.

## Rollback

Die Datenbank liegt im Volume `pgdata`. Vor einem riskanten Deploy:

```bash
ssh hive "cd /mnt/tank/apps/matthias && docker compose exec -T postgres \
  pg_dump -U matthias matthias | gzip > backup-$(date +%F-%H%M).sql.gz"
```

Bei einem Fehler: vorherigen Commit auschecken und erneut deployen. Migrationen
sind additiv; ein Rollback der Anwendung ist ohne Datenverlust möglich, solange
keine neue Migration produktiv genutzt wurde.

## Health

- `GET /healthz` – Prozess läuft
- `GET /readyz` – Datenbank erreichbar
- Logs: `docker compose logs -f api`
