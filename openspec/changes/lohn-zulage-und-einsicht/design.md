# Design

## Datenmodell (Migration `081_wage_allowance_45b_scope.sql`)

- `employee_wages.allowance_45b_cents INTEGER CHECK (allowance_45b_cents > 0)`, nullbar.
- `CONSTRAINT employee_wages_allowance_needs_hourly CHECK (allowance_45b_cents IS NULL OR hourly_cents IS NOT NULL)`: eine Zulage nur mit Grundlohn je Stunde.
- `hourly_cents` heißt fachlich ab jetzt „Grundlohn je Stunde“. Bestehende Zeilen behalten ihren Wert ohne Zulage, der Gesamtstundenlohn bleibt also gleich. Die Spalte wird nicht umbenannt, damit Änderungsverlauf und Datenauskunft alter Stände lesbar bleiben.
- Eigene Rollen (`roles.permissions`) mit dem Grant `verguetung.lesen` ohne Reichweite bekommen `verguetung.lesen:alle`. So sieht niemand nach der Migration weniger als vorher.
- Gesamtstundenlohn = `hourly_cents + coalesce(allowance_45b_cents, 0)`. Er wird nur berechnet, nicht gespeichert.

## API

- `Wage` und `wageRequest` bekommen `allowance45bCents` (Cent, optional) und `totalHourlyCents` (nur in Antworten). `hourlyCents` bleibt der Grundlohn. Ohne Grundlohn, aber mit Zulage antwortet `POST /employees/{id}/wages` mit `422`, `fields.allowance45bCents = "needs_hourly"` und „Die Zulage § 45b gilt nur zusammen mit einem Stundenlohn“.
- `currentWage` in der Mitarbeiterantwort enthält dieselben Felder.

## Rechte

- Katalog: `verguetung.lesen` bekommt `Scopes: allTeam` (Alle, Eigene Teams). `verguetung.bearbeiten` bleibt ohne Reichweite.
- Vorlagen: Büro, Geschäftsführung und Verwaltung behalten alle Rechte (`verguetung.lesen:alle`, `verguetung.bearbeiten`). PDL bekommt `verguetung.lesen:alle`, Teamleitung `verguetung.lesen:team`. Betreuungskraft und Kunde bekommen nichts.
- Reichweite „Eigene Teams“: Eine Kraft gehört zum Team der Teamleitung, wenn `employees.team` gleich dem Team des Zugangs ist (wie `teamScopeCond` in `scope.go`). Bei anderen Kräften fehlt `currentWage` in der Mitarbeiterantwort, und `GET /employees/{id}/wages` antwortet mit `403`.
- An dieselbe Prüfung je Kraft müssen alle Stellen, die heute `can(c, "verguetung.lesen")` fragen: `currentWages` (`employee_wages.go:37`), `listWages`, der Änderungsverlauf (`handlers_changes.go:14`, `changes_store.go:221`) und die Datenauskunft (`handlers_personal_data.go:198`). Dort entscheidet heute ein einziges Ja oder Nein für den ganzen Mandanten, künftig die Reichweite je Kraft.
- Die Teamleitung hat kein `mitarbeitende.lesen` mit Teamreichweite; ihr Team kommt aus dem Zugang (`users.team`). Ohne Team sieht sie keine Löhne.

## Import

- Feld `hourlyWage`: Bezeichnung „Grundlohn je Stunde“. Aliasse in dieser Reihenfolge: „Grundlohn €/Std.“, „Grundlohn“, „Stundenlohn“, „Lohn €/Std.“, „Stundenlohn €“. „Gesamtlohn €/Std.“ gilt nur, wenn keine Spalte der Datei zu einem der anderen Aliasse passt.
- Neues Feld `allowance45b`, Bezeichnung „Zulage § 45b je Stunde“, Aliasse „Zulage §45b €/Std.“, „Zulage § 45b €/Std.“, „Zulage §45b“, „Zulage § 45b“, „Zulage 45b“. Gelesen wird es wie die anderen Beträge. Eine Zulage ohne Grundlohn in derselben Zeile ist ein Fehler der Zeile. Das Feld fällt unter die Lohnspalten, die nur mit `verguetung.bearbeiten` importiert werden dürfen.
- Der Import legt wie bisher nur neue Kräfte an. Für Kräfte, die schon in Nahbar stehen, trägt das Büro die Aufteilung im Lohndialog ein. Ein Eintrag am selben „gültig ab“ ersetzt den alten.

## App

- Lohndialog mit „Grundlohn €/Std.“, „Zulage § 45b €/Std.“ und „Monatsgehalt“. Die Summe erscheint beim Tippen.
- Mitarbeiterseite und Historie zeigen „14,50 € + 0,50 € Zulage § 45b = 15,00 €/Std. seit 01.02.2025“. Ohne Zulage steht dort wie bisher „14,50 €/Std. seit …“.
- Der Rolleneditor zeigt für „Löhne ansehen“ die Reichweite (Alle, Eigene Teams), wie bei anderen Berechtigungen mit Reichweite.

## Datenschutz

- Löhne sind Personaldaten. Die PDL sieht künftig alle Löhne, die Teamleitung die ihres Teams. Beide Rollen dürfen sie nicht ändern. Jede Änderung steht weiter im Änderungsverlauf.
- Webhooks, Assistent und MCP geben Löhne wie bisher nur aus, wo sie es heute tun. An deren Verhalten ändert diese Änderung nichts.

## Deployment

Migration 081, keine neue Umgebungsvariable. Der Hive-Compose-Stack bleibt unverändert.

## Tests

- Journey-Test `TestJourneyLohnZulageUndEinsicht` in `apps/api/internal/e2etest/journey_lohn_zulage_einsicht_test.go`: Matthias (demo@) trägt für Petra Grundlohn und Zulage ein, Nicole (team@) sieht Petras Lohn, aber nicht den Lohn einer Kraft aus Team B, und Petra (feld@) sieht keinen Lohn.
- Story-Tests in `apps/api/internal/e2etest/story_lohn_zulage_einsicht_test.go` (anfangs `pending`).
