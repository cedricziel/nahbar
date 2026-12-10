# Proposal

## Why

Matthias führt mit jeder neuen Kundin ein Erstgespräch nach seiner „Checkliste Erstgespräch“ auf Papier. Im Video-Feedback vom 09.12.2026 hat er gezeigt, dass Nahbar viele Punkte dieser Liste nicht kennt. Er überträgt sie heute in Notizen oder gar nicht, und Petra erfährt vor Ort nicht, wie sie das Haus findet, was zu tun ist oder dass die Kundin insulinpflichtig ist. Besonders wichtig ist ihm, ob schon ein ambulanter Pflegedienst im Haus ist.

## What Changes

- Neue Capability **Erstgespräch** mit diesen Feldern am Kunden:
  - E-Mail für Rechnungen (getrennt von der E-Mail der Kundin)
  - Wegbeschreibung (Freitext)
  - Ambulanter Dienst im Haus (ja / nein / unbekannt) und, bei ja, welcher
  - Hausarzt (Name, Telefon)
  - Was ist zu tun: Auswahl aus einer Aufgabenliste des Mandanten plus Freitext
  - Absprachen (Freitext)
  - Gesundheitliche Besonderheiten: Auswahl aus einer Textbaustein-Liste des Mandanten plus Freitext
  - Woher kennen Sie uns: Auswahl aus einer Liste des Mandanten, „Sonstiges“ mit Freitext
  - Versicherungsart: gesetzlich oder privat versichert
- Der Mandant pflegt die drei Auswahllisten (Aufgaben, Besonderheiten, Herkunft) in den Einstellungen; neue Mandanten erhalten Vorgaben.
- Petra sieht in der Feld-App bei ihrem veröffentlichten Einsatz Wegbeschreibung, Aufgaben, Absprachen und gesundheitliche Besonderheiten, neben den bestehenden Kundenhinweisen (`einsatzhinweise-und-kontakte`).
- Alle Felder stehen im Änderungsverlauf des Kunden.

Schon vorhanden und nicht Teil dieser Änderung: Prüfung der Versichertennummer, Angehörige mit Vollmacht oder Betreuung (#518), gewünschte Tage und Häufigkeit (Betreuungsbedarf, künftig Change `planungsrhythmus`).

Nicht-Ziele: gewünschte Budgets (Privat, § 45b, § 45a, Verhinderungspflege, Budget Vorjahr und aktuelles Jahr), weil die Budgetkaskade noch offen ist und auf der Entscheidungsliste steht; ICD-10-Codes; Versand von Rechnungen per E-Mail (die Rechnungs-E-Mail wird gespeichert und angezeigt, einen Versand gibt es heute nicht); Auswertung der Herkunft über eine Häufigkeitsliste hinaus; Anzeige der Felder im Kundenportal; Import der neuen Felder; Kundenfoto (Change `kundenfoto`).

## Capabilities

### New Capabilities

- `erstgespraech`: Angaben aus dem Erstgespräch am Kunden, Auswahllisten des Mandanten und ihre Anzeige in der Feld-App.

### Modified Capabilities

Keine.

## Impact

- **Backend:** neue Spalten an `clients`, neue Tabelle für Auswahllisten je Mandant mit Vorgaben, Routen zum Pflegen der Listen, erweiterte Kunden- und Einsatzantworten.
- **Frontend:** Abschnitt „Erstgespräch“ im Kundendialog und auf der Kundenseite, Einstellungsseite für die Listen, Anzeige in der Feld-App.
- **Deployment:** eine Migration; der Hive-Compose-Stack bleibt unverändert.
- **Datenschutz:** Gesundheitliche Besonderheiten und Hausarzt sind Gesundheitsdaten (Art. 9 DSGVO). Siehe `design.md`.
