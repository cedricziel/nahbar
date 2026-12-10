# Proposal

## Why

Matthias rechnet im Alltag fast nur eine Leistung ab: „Unterstützung im Alltag“. Zu jedem Einsatz gehört bei ihm eine Anfahrtspauschale, die er heute im Altsystem mitführt (Videofeedback vom 09.12.2026). Nahbar rechnet jede Leistung nach Minuten ab. Eine Pauschale je Einsatz lässt sich nicht anlegen, und das Büro müsste sie auf jeder Rechnung von Hand ergänzen. Das vergisst es, und Budgetkonto und Leistungsnachweis stimmen dann nicht mit der Rechnung überein.

Die bestehende Regel „Rechnung ohne Fahrtkosten“ (Capability `fahrtkosten`) bleibt richtig: Kilometergeld ist eine interne Erstattung an Mitarbeitende und gehört nie auf eine Kundenrechnung. Die Anfahrtspauschale ist dagegen eine Leistung an die Kundin mit festem Preis aus dem Leistungskatalog.

## What Changes

- Eine Leistung im Katalog kann nach Zeit (wie heute) oder **pauschal je Einsatz** abgerechnet werden.
- Eine zeitbasierte Leistung kann eine pauschale Leistung als **automatische Zusatzleistung** nennen, etwa „Unterstützung im Alltag“ → „Anfahrtspauschale“.
- Beim Erzeugen einer Rechnung entsteht für jeden abgerechneten Einsatz der Hauptleistung genau einmal die Zusatzleistung: eine Rechnungsposition mit Anzahl × Preis zum Preis, der am Einsatztag gilt.
- Die Pauschale verbraucht Budget wie die Hauptleistung, geht in Budgetprüfung, Aufteilung bei Überschreitung, Monatsabrechnung und Leistungsnachweis ein.
- Doppelbesetzung: eine Pauschale je Einsatz, nicht je Kraft. Ausfall (kurzfristige Absage): keine Pauschale. Beides sind Vorgaben, die Matthias bestätigen soll.
- Die Regel „Rechnung ohne Fahrtkosten“ wird klargestellt: Sie betrifft Kilometergeld, nicht die Anfahrtspauschale.

Nicht-Ziele: Pauschalen nach Entfernung oder Zonen, Pauschalen für Einsätze ohne Hauptleistung, mehrere Zusatzleistungen je Leistung, eine Anfahrtspauschale auf Rechnungen, die vor der Änderung erzeugt wurden, Kilometergeld auf Kundenrechnungen, Pauschalen in der Feld-App anzeigen oder abwählen.

## Capabilities

### New Capabilities

- `anfahrtspauschale`: Pauschale Leistungen je Einsatz und ihre automatische Abrechnung mit einer Hauptleistung.

### Modified Capabilities

Keine. Die Regel „Rechnung ohne Fahrtkosten“ aus `fahrtkosten` liegt noch in der Änderung `mvp-prototyp`; diese Änderung ergänzt sie um eine eigene Anforderung, statt sie zu ersetzen.

## Impact

- **Backend:** Katalogfelder für Abrechnungsart und Zusatzleistung (Migration), Rechnungserzeugung mit Pauschalpositionen, Rechnungsposition mit Anzahl statt Minuten, Budgetkonto und Prognose zählen Pauschalen mit.
- **Frontend:** Katalogdialog mit Abrechnungsart und Zusatzleistung, Rechnungsdetail zeigt „Anzahl“ statt „Dauer“ bei Pauschalen.
- **Deployment:** nur die Migration; der Hive-Compose-Stack bleibt unverändert.
- **Datenschutz:** keine neuen Personendaten. Rechnungspositionen der Pauschale unterliegen derselben Aufbewahrung wie andere Rechnungsdaten (zehn Jahre nach § 147 AO).
