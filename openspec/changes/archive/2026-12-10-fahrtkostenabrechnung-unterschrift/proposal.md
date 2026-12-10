# Proposal

## Why

Matthias will Fahrtkosten je Fahrt von Kunde zu Kunde abrechnen und nach der Genehmigung eine Abrechnung erzeugen, die die Kraft unterschreibt und die dann zur Auszahlung geht (Video-Feedback vom 09.12.2026).

Das meiste gibt es schon:

- Nahbar leitet die Fahrten einer Kraft je Tag aus den Einsätzen ab: von zu Hause oder dem Büro zum ersten Kunden, von Kunde zu Kunde und zurück (`travel/plan.go`). Jede Fahrt hat Von, Nach, Kilometer und Betrag.
- Die Monatsabrechnung je Kraft durchläuft Entwurf, Eingereicht, Genehmigt oder Abgelehnt; genehmigte Abrechnungen lassen sich als PDF und CSV exportieren, dazu ein Lohnexport aller genehmigten Abrechnungen eines Monats.

Es fehlt die Unterschrift der Kraft. Heute druckt das Büro das PDF aus und lässt es unterschreiben, oder es verzichtet darauf.

## What Changes

- Nach der Genehmigung erscheint die Abrechnung in der Feld-App der Kraft zur Unterschrift, mit einem Hinweis in der App.
- Die Kraft sieht Fahrten und Summen, unterschreibt mit dem Finger und bestätigt. Danach ist die Abrechnung „unterschrieben“; Unterschrift, Name und Datum stehen im PDF.
- Das Büro sieht in der Fahrtkostenseite, welche genehmigten Abrechnungen noch nicht unterschrieben sind, und kann danach filtern. Einzel-CSV und Lohnexport erhalten die Spalte „Unterschrieben am“.

Nicht-Ziele:

- Export in eine Buchhaltungs- oder Lohnsoftware (Lexware oder andere): Zielsystem und Format sind eine offene Entscheidung (siehe `docs/feedback/2026-12-09-matthias-video.md`).
- Sperre des Lohnexports bis zur Unterschrift. Matthias hat am 10.12.2026 entschieden (A16), dass das Büro Fahrtkosten erst nach der Unterschrift auszahlt; die Sperre folgt in der Change `lohnexport-nach-unterschrift`.
- Qualifizierte elektronische Signatur, Unterschrift auf Papier einscannen, Unterschrift durch das Büro.

## Capabilities

### New Capabilities

- `fahrtkosten-unterschrift`: Unterschrift der Kraft unter ihrer genehmigten Fahrtkostenabrechnung.

### Modified Capabilities

Keine. Die Anforderungen „Monatsabrechnung“, „Freigabe“ und „Lohnexport“ aus `mvp-prototyp` gelten weiter.

## Impact

- **Backend:** Spalten `signed_at`, `signed_by` und `signature_data` an `travel_statements` (Migration), Route `POST /travel-statements/{id}/sign`, Hinweis an die Kraft nach der Genehmigung, PDF und CSV um die Unterschrift ergänzt.
- **Frontend:** Karte „Fahrtkosten unterschreiben“ in der Feld-App mit dem vorhandenen Unterschriftenfeld; Spalte und Filter „Unterschrift“ auf der Fahrtkostenseite.
- **Deployment:** nur die Migration; der Hive-Compose-Stack bleibt unverändert.
- **Datenschutz:** Die Unterschrift ist ein personenbezogenes Datum der Kraft. Sie wird mit der Abrechnung aufbewahrt und gelöscht, wie die Abrechnung selbst (Aufbewahrung der Lohnunterlagen). Die Rohstandorte der Fahrten bleiben unberührt.
