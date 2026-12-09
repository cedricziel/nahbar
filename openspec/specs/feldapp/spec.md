# feldapp Specification

## Purpose

TBD - created by archiving change einsatzdauer-in-der-feld-app. Update Purpose after archive.

## Requirements

### Requirement: Geplante Dauer im Tagesplan und im Einsatzdetail

Die Feld-App MUST zu jedem Einsatz im Tagesplan („Heute“) und im Einsatzdetail den geplanten Beginn, das geplante Ende und die geplante Dauer in Minuten zeigen, etwa „09:00 – 10:30 · 90 Min.“. Die Dauer MUST aus dem geplanten Beginn und Ende des Einsatzes berechnet werden, also nach einer Verschiebung aus den neuen Zeiten. Uhrzeiten MUST zweistellig im 24-Stunden-Format erscheinen. Ein Check-in oder Check-out MUST die angezeigte geplante Dauer nicht ändern. Die Anzeige MUST auch offline aus dem zuletzt geladenen Plan funktionieren.

#### Scenario: Dauer im Tagesplan

- **WHEN** Petra die Feld-App öffnet und heute bei Frau Meier von 09:00 bis 10:30 eingeplant ist
- **THEN** zeigt die Karte des Einsatzes „09:00 – 10:30“ und „90 Min.“

#### Scenario: Dauer im Einsatzdetail

- **WHEN** Petra den Einsatz bei Frau Meier von 09:00 bis 10:30 öffnet
- **THEN** zeigt die Zeile „Zeitfenster“ das Datum, „09:00 – 10:30“ und „90 Min.“

#### Scenario: Geplante Dauer nach einer Verschiebung

- **WHEN** Nicole den veröffentlichten Einsatz bei Frau Meier auf 14:00 bis 16:00 verschiebt und Petra ihren Tagesplan neu lädt
- **THEN** zeigen Karte und Einsatzdetail „14:00 – 16:00“ und „120 Min.“, und die Karte trägt „Geändert“

#### Scenario: Geplante Dauer bleibt beim Check-in

- **WHEN** Petra beim Einsatz von 09:00 bis 10:30 um 09:12 eincheckt
- **THEN** zeigt das Einsatzdetail weiter „09:00 – 10:30“ und „90 Min.“, und die laufende Zeit erscheint getrennt davon
