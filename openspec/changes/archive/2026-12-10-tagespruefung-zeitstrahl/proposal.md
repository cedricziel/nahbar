# Proposal

## Why

Die Tagesprüfung (`leistungsfreigabe`) listet die Einsätze eines Tages untereinander, jeden mit Plan- und Ist-Zeit in Textform. Nicole prüft so Einsatz für Einsatz, sieht aber nicht, wie der Tag einer Betreuungskraft verlief: wo Lücken waren, wo ein Einsatz in den nächsten hineinlief, wann der Arbeitstag begann. Matthias hat in seiner Rückmeldung vom 9. Dezember 2026 die grafische Soll/Ist-Ansicht seines bisherigen Programms gezeigt: je Betreuungskraft ein Zeitstrahl mit dem geplanten Arbeitstag, den geplanten Einsätzen und den tatsächlich erbrachten Leistungen, darunter eine Tabelle „geplant gegen erledigt“ mit Beginn, Ende, Dauer, Kilometern und Abweichung. Nicole arbeitet mit dieser Ansicht gern.

## What Changes

- Die Tagesprüfung bekommt die Ansichten **Liste** (heute, Vorgabe) und **Zeitstrahl**. Die Wahl steht im Pfad als `/day-review?date=…&view=zeitstrahl`, damit ein Link die Ansicht behält.
- **Zeitstrahl:** je Betreuungskraft eine Zeile mit drei Spuren auf einer gemeinsamen Stundenachse:
  - **Arbeitstag:** der geplante Arbeitstag vom ersten geplanten Beginn bis zum letzten geplanten Ende ihrer nicht abgesagten Einsätze, darüber der tatsächliche Arbeitstag aus `arbeitszeit`, sofern einer erfasst ist. Der Dienstplan kennt keine Schichten; der geplante Arbeitstag ergibt sich deshalb aus den Einsätzen.
  - **Soll:** ein Balken je geplantem Einsatz.
  - **Ist:** ein Balken je tatsächlich erbrachtem Einsatz.
- **Tabelle „Soll und Ist“** unter dem Zeitstrahl, mit der gemeinsamen Tabelle: Betreuungskraft, Kunde, Soll Beginn, Soll Ende, Soll Dauer, Ist Beginn, Ist Ende, Ist Dauer, km, Abweichung in Minuten; Summenzeile, Sortierung, Spaltenfilter und CSV-Export.
- Festgelegtes Verhalten für fehlenden Check-out, abgesagte und nicht stattgefundene Einsätze, Doppelbesetzung, Tage ohne Einsätze und schmale Bildschirme (320 px).
- Freigeben und Zeiten korrigieren bleiben in beiden Ansichten möglich; ein Tipp auf einen Balken öffnet den Einsatz mit diesen Aktionen.

Nicht-Ziele: Schichten oder Dienste im Dienstplan (Matthias hat am 10.12.2026 bestätigt, dass der Tag vom ersten bis zum letzten Einsatz reicht, A30), Fahrtbalken zwischen den Einsätzen, eine Wochen- oder Monatsansicht des Zeitstrahls, Bearbeiten durch Ziehen der Balken, neue Prüf- oder Freigaberegeln (sie bleiben wie in `leistungsfreigabe`), ein PDF der Ansicht, Einsätze anderer Teams für die Teamleitung.

## Capabilities

### New Capabilities

- `tagespruefung-zeitstrahl`: Grafischer Soll/Ist-Vergleich je Betreuungskraft und Tag mit Vergleichstabelle in der Tagesprüfung.

### Modified Capabilities

Keine. Die Regeln der Tagesprüfung aus `leistungsfreigabe` (Umfang nach Team, Hervorhebung über 30 Minuten, Freigabe) gelten unverändert für beide Ansichten.

## Impact

- **Backend:** Die Antwort der Tagesprüfung nennt je Einsatz zusätzlich die Betreuungskraft als ID und die Kilometer der Fahrt zu diesem Einsatz (Summe der Fahrten mit Verweis auf den Einsatz) und je Betreuungskraft ihren Arbeitstag des Datums, sofern erfasst. Keine Migration.
- **Frontend:** Umschalter und Zeitstrahl in `apps/app/lib/screens/day_review.dart`; die Tabelle nutzt `NahbarTable`. Der Zeitstrahl wird als gemeinsames Widget angelegt und im Komponenten-Inventar eingetragen.
- **Deployment:** API- und Web-Build; der Hive-Compose-Stack bleibt unverändert.
- **Datenschutz:** Kilometer und Arbeitstag sehen nur Zugänge mit „Leistungen prüfen und freigeben“ in ihrem Umfang, wie die Tagesprüfung selbst. Keine Standortpunkte, nur Distanzen.
