# Design

## Datenmodell

`travel_statements` erhält:

- `signed_at TIMESTAMPTZ` (null bis zur Unterschrift),
- `signed_by UUID` (Benutzer, der unterschrieben hat; muss der Zugang der Kraft sein),
- `signature_data TEXT NOT NULL DEFAULT ''` (Bild der Unterschrift im selben Format wie bei Einsätzen).

Der Status bleibt `approved`; „unterschrieben“ ist abgeleitet aus `signed_at`. So bleiben Filter, Lohnexport und Assistenz-Werkzeuge, die mit `approved` arbeiten, gültig. Die API liefert zusätzlich `signatureState`: `not_required` (nicht genehmigt), `open` oder `signed`.

## Ablauf

1. `POST /travel-statements/{id}/approve` legt nach der Genehmigung einen Hinweis für die Kraft an (Capability `hinweise`): „Deine Fahrtkostenabrechnung November 2026 ist genehmigt und wartet auf deine Unterschrift.“ Hat die Kraft keinen Zugang, entfällt der Hinweis.
2. Die Feld-App zeigt offene Abrechnungen als Karte mit Zeitraum, Fahrten (Datum, Von, Nach, km), Kilometersatz und Betrag. „Unterschreiben“ öffnet das vorhandene Unterschriftenfeld.
3. `POST /travel-statements/{id}/sign` mit `signature`: erlaubt nur dem Zugang, der mit der Kraft der Abrechnung verknüpft ist. Antwortet `409`, wenn die Abrechnung nicht genehmigt oder schon unterschrieben ist, `422` bei leerer Unterschrift, `403` für alle anderen Zugänge, auch für das Büro.
4. Eine unterschriebene Abrechnung ist unveränderlich; die bestehende Regel, dass genehmigte Abrechnungen nicht erneut eingereicht werden, deckt das ab.

Offline: Die Feld-App legt die Unterschrift in die bestehende Offline-Warteschlange und sendet sie, sobald eine Verbindung besteht.

## PDF und CSV

- PDF: Unter den Summen ein Block „Bestätigung der Mitarbeiterin / des Mitarbeiters“ mit dem Satz „Ich bestätige, dass ich die aufgeführten Fahrten dienstlich durchgeführt habe.“, dem Bild der Unterschrift, Name und Datum. Ohne Unterschrift steht dort eine leere Unterschriftszeile, damit das Papierverfahren weiter möglich ist.
- Einzel-CSV und Lohnexport: neue Spalte „Unterschrieben am“ (Datum oder leer) am Ende, damit bestehende Auswertungen nach Spaltenposition nicht brechen.

## Rechte

Unterschreiben ist an die Person gebunden, nicht an eine Berechtigung. Lesen wie bisher über `fahrtkostenabrechnungen.lesen`.

## Datenschutz und Aufbewahrung

Die Unterschrift gehört zur Abrechnung und teilt ihre Aufbewahrung (Lohnunterlagen). Sie gehört zur Datenauskunft der Kraft. Das Änderungsprotokoll hält die Unterschrift fest, ohne das Bild zu speichern (nur „unterschrieben am“).

## Deployment

Eine Migration, keine neue Umgebungsvariable.
