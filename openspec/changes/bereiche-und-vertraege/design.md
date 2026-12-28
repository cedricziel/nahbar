# Design

## Status

Der vorhandene Status bleibt führend. Neu ist ein Verlauf mit Status, erstem Tag, Grund und bei einer Pause dem voraussichtlichen Ende. Die Migration übernimmt den heutigen Status als ersten Eintrag ohne Grund und Datum. Bis Interessent und Warteliste gebaut sind, gibt es weiter nur aktiv, pausiert und beendet.

Eine Pause sagt keine Einsätze ab. Dafür gibt es die Abwesenheiten, die auch die Folgen für den Dienstplan regeln. Die App nennt die geplanten Einsätze im Zeitraum und führt dorthin.

## Vertrag

Das vorhandene Vertragsende und seine Vorschau auf den Dienstplan bleiben. Hinzu kommen Art, Beginn und Kündigung. Der Vertrag selbst liegt als Kundendokument in der Akte.

## Berechtigungen

| Berechtigung | buero, geschaeftsfuehrung, verwaltung | pdl | teamleitung | betreuungskraft, kunde |
| --- | --- | --- | --- | --- |
| `vertraege.lesen` | ja | ja | ja | nein |
| `vertraege.bearbeiten` | ja | ja | nein | nein |
| `zahlungsweg.lesen` | ja | nein | nein | nein |
| `zahlungsweg.bearbeiten` | ja | nein | nein | nein |

Die Verteilung folgt „Rollen & Sichtbarkeit“ der Skizze: Bankdaten sehen nur Verwaltung und Geschäftsführung, dazu der Admin. Eigene Rollen können die Rechte frei vergeben. Die Rechte an Verträgen gehören zum Modul `kern`, die am Zahlungsweg zum Modul `abrechnung`.

Das vorhandene Recht `bankverbindung.lesen` passt hier nicht: Es zeigt das Konto des Betriebs, auch in Rollen ohne Zugang zu Bankdaten der Kunden.

Den Status dürfen weiter Zugänge mit `klienten.bearbeiten` ändern.

Das Änderungsprotokoll ist ein zweiter Weg zu denselben Inhalten. Deshalb gilt dort zusätzlich zu `aenderungen.lesen` das Leserecht des jeweiligen Inhalts samt Reichweite der Kunden, in der App, der API und den Werkzeugen des Assistenten. So behandelt Nahbar heute schon Vergütung und Personalakte.

## Datenschutz und Aufbewahrung

- Gründe wie Krankenhaus oder Tod sind Gesundheitsdaten. Sie stehen nur im Reiter und nicht im Kundenkopf.
- Die IBAN liegt verschlüsselt in der Datenbank. Die App zeigt nur die letzten vier Stellen und die ganze Nummer erst auf Wunsch. Das Änderungsprotokoll nennt die Änderung ohne IBAN; das Zugriffsprotokoll hält das Anzeigen fest.
- Vertragsdaten und Statusverlauf bleiben bis zum Ende aller Fristen, das SEPA-Mandat bis zum Ende der Frist für Abrechnungsunterlagen.

## Deployment

Die Verschlüsselung der IBAN braucht einen Schlüssel als neue Umgebungsvariable im Hive-Compose-Stack. Er muss vor dem Deploy gesetzt und getrennt von den Datenbanksicherungen aufbewahrt werden. Ohne Schlüssel startet die API und bietet die Lastschrift nicht an.
