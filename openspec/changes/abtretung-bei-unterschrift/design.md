# Design

## Kontext

Bisher standen Abtretung und Gültigkeit am Kunden (`clients.assignment_signed`, `assignment_valid_from`, `assignment_valid_until`, Migration 018). `assignment_signed` ist in der Datenbank mit „ja“ vorbelegt, auch bei privat abgerechneten Kunden.

## Entscheidungen

- **Eigene Tabelle.** `assignment_declarations` hält je Kunde und Budget beliebig viele Erklärungen nacheinander. So bleibt nach einem Widerruf nachvollziehbar, was wann galt.
- **Überschneidungen** verhindert die API unter einer Sperre auf dem Kunden. Eine Datenbankregel bräuchte die Erweiterung `btree_gist`, die in der Datenbank nicht installiert ist.
- **Widerruf** setzt „gültig bis“ auf den letzten gültigen Tag. Erklärungen werden nicht gelöscht.
- **Deckung eines Zeitraums.** `assignment_covers` prüft jeden Tag. Zwei Erklärungen, die aneinander anschließen, decken einen Zeitraum gemeinsam. Rechnung und Monatsabrechnung nutzen dieselbe Funktion.
- **Kundenformular.** Häkchen und Daten bleiben in Formular und API. Sie schreiben in die zuletzt gegebene Erklärung für den Entlastungsbetrag oder legen sie an. So arbeiten ältere Apps weiter. „Gültig ab“ ist für neue Erklärungen Pflicht.
- **Dokument.** Die hochgeladene Papiererklärung bleibt ein Kundendokument der Art „Abtretung“. `POST /clients/{id}/documents?kind=abtretung&declarationId=…` ordnet sie der Erklärung zu.
- **API.** `GET /clients/{id}/assignment-declarations` (Recht `klienten.lesen`; ein Kunde sieht nur die eigenen), `POST` auf denselben Pfad und `POST …/{declarationId}/withdrawal` mit `validUntil` (Recht `klienten.bearbeiten`).

## Übernahme bestehender Daten

- Jeder an die Pflegekasse abgerechnete Kunde mit „unterschrieben“ bekommt eine Papiererklärung für den Entlastungsbetrag mit denselben Daten und dem neuesten Dokument der Art „Abtretung“. Ein fehlender Beginn bleibt leer und wird nicht erfunden.
- Privat abgerechnete Kunden bekommen keine Erklärung, weil das vorbelegte „ja“ nichts belegt.
- Die alten Spalten bleiben mit ihrem letzten Stand stehen und werden nicht mehr geschrieben.

## Deployment

Migration 094 legt eine Tabelle und eine Funktion an und schreibt keine bestehende Tabelle um. Keine neue Umgebungsvariable; der Hive-Compose-Stack bleibt unverändert. Ein Rückbau auf das vorige Image liest wieder die alten Spalten; seither erfasste Änderungen fehlen dort.

## Datenschutz und Aufbewahrung

Die Tabelle ist je Mandant abgeschottet wie `client_documents`. Datenauskunft (`abtretungen.json`) und Änderungsprotokoll enthalten die Erklärungen. Beim Löschen eines Kunden gehen sie samt Protokolleinträgen mit; beim Archivieren bleiben sie als Abrechnungsbeleg.
