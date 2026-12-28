# Design

## Kontext

Die Monatsunterschrift steht in `care_proofs` (Migration 046), die Abtretungserklärung in `clients.assignment_signed` mit Gültigkeit (Migration 018). Den Monat unterschreibt nur die Kundin in ihrer Ansicht; die Feld-App bietet die Monatsunterschrift nicht an.

## Entscheidungen

- **Auswahl an der Unterschrift.** `care_proofs.assignment_entlastung` und `assignment_verhinderung` sind beide leer („nicht gefragt“) oder beide gesetzt. Eine Datenbankregel verhindert halbe Antworten und eine Auswahl ohne Unterschrift. Eine neue Unterschrift vor der Monatsfreigabe ersetzt Unterschrift und Auswahl zusammen; danach ist beides gesperrt.
- **Voreinstellung.** `clients.assignment_default_entlastung` ist leer, solange die Verwaltung nichts gesetzt hat. Dann gilt die Erklärung, wenn sie an mindestens einem Tag des Monats gültig ist; so ist auch der erste, angebrochene Monat vorbelegt. Die Ableitung geschieht beim Lesen, damit neue Kunden und geänderte Daten ohne Nachpflege stimmen. Ein gesetzter Wert bleibt, auch wenn sich die Erklärung ändert. `assignment_default_verhinderung` beginnt mit „nein“.
- **API.** `POST /clients/{id}/care-proof/signature` nimmt zusätzlich `assignments: {entlastung, verhinderung}`; ohne das Feld gilt „nicht gefragt“, eine halbe Antwort ergibt `400`. Der Leistungsnachweis liefert `assignmentDefaults` und nach einer Auswahl `assignments`. `PUT /clients/{id}/assignment-defaults` (Recht `klienten.bearbeiten`) ändert nur die mitgeschickten Werte. `GET /care-proofs` liefert zusätzlich `assignmentWithdrawn`.
- **App.** Die App fragt nur, wenn der Server `assignmentDefaults` liefert. Die Voreinstellung hat einen eigenen Dialog auf der Seite „Unterschriften“, erreichbar mit `klienten.bearbeiten`.
- **PDF.** Die Zeile steht unten auf dem Monatsblatt, direkt unter „Monatsunterschrift vom …“, weil sie zu dieser Unterschrift gehört. Ohne Auswahl entfällt sie.

## Deployment

Migration 091 ergänzt Spalten ohne Umschreiben der Tabellen. Keine neue Umgebungsvariable; der Hive-Compose-Stack bleibt unverändert.

## Datenschutz und Aufbewahrung

Die Auswahl ist ein Abrechnungsbeleg wie der Zeitpunkt der Unterschrift. Beim Löschen der Pflegedokumentation geht das Unterschriftsbild; Zeitpunkt und Auswahl bleiben bis zum Ende der Aufbewahrung der Abrechnung. Datenauskunft und Änderungsprotokoll enthalten die neuen Felder.
