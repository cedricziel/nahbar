# Proposal

## Why

Petra meldet sich krank, und Nicole muss für jeden betroffenen Einsatz eine Vertretung finden (S13). Heute kann sie Krankmeldungen erfassen, und `GET /absences/{id}/affected-visits` liefert die betroffenen Einsätze. Der Dialog „Vertretung zuweisen“ listet dann aber alle aktiven Mitarbeitenden ohne Reihenfolge, und die Konfliktprüfung meldet erst beim Speichern, wer nicht kann. Nicole muss im Kopf behalten, wen Frau Meier mag, wen sie nicht möchte und wer schon bei ihr war. Das System kennt diese Wünsche nicht. Nach der Umplanung erfährt nur der Webhook `visit.substituted` davon; weder die neue Betreuungskraft noch die Kundin bekommen etwas mit.

## What Changes

- **Betroffene Einsätze:** Nach einer Krankmeldung liegen die betroffenen Einsätze (geplant und laufend, im Zeitraum, nach Beginn sortiert) sofort vor. Das gibt es schon; es wird als Szenario festgehalten und getestet.
- **Wünsche am Kunden:** Jeder Kunde bekommt drei Angaben: „Vertretung gewünscht“ (ja oder nein, Standard ja), bevorzugte Mitarbeitende und ausgeschlossene Mitarbeitende. Wer ausgeschlossen ist, wird für diesen Kunden nie vorgeschlagen.
- **Vertretungsvorschlag je Einsatz:** Das System liefert eine Rangliste der verfügbaren Mitarbeitenden: bevorzugte zuerst, dann bekannte Betreuungskräfte (mehr abgeschlossene Einsätze beim Kunden zuerst), dann die übrigen. Jeder Eintrag nennt seine Gründe und Warnungen.
- **Information nach der Umplanung:** Die neue und die bisherige Betreuungskraft erhalten einen Hinweis (Capability `hinweise`). Eine Kundin mit App-Zugang erhält ebenfalls einen Hinweis mit dem Vornamen der Vertretung. Für Kunden ohne App-Zugang zeigt die Umplanung, dass sie noch telefonisch zu informieren sind.

Nicht-Ziele: Rückfrage und Zusage der Vertretung vor der Zuweisung (die Klärung mit den Mitarbeitenden bleibt ein Gespräch außerhalb der App), automatische Zuweisung ohne Nicole, Fahrzeit oder Entfernung im Ranking, Begründungen für Ausschlüsse, Versand per SMS oder E-Mail (gehört zu S16), eine Vertretung über mehrere Einsätze in einem Schritt.

## Capabilities

### New Capabilities

- `vertretungsvorschlag`: Betroffene Einsätze einer Krankmeldung, Vertretungswünsche am Kunden, Rangliste je Einsatz und Information nach der Umplanung.

### Modified Capabilities

Keine. Die Anforderung „Vertretung“ der Capability `dienstplanung` im Change `mvp-prototyp` bleibt gültig; dieser Change ergänzt sie.

## Impact

- **Backend:** drei Felder am Kunden (Migration), `GET /api/v1/visits/{id}/substitute-suggestions`, Hinweise in `substituteVisit` (setzt `hinweise-in-der-app` voraus), Kennzeichen „Kunde informiert“ am Einsatz.
- **Frontend:** Kundenformular mit den Wünschen, Dialog „Vertretung zuweisen“ mit Rangliste und Gründen, Hinweis „Kunde bitte telefonisch informieren“.
- **Deployment:** nur die Migration; der Hive-Compose-Stack bleibt unverändert.
- **Datenschutz:** Ausschlüsse und Präferenzen sind Wünsche der Kundinnen und stehen nur Büro, Pflegedienstleitung und Teamleitung zur Verfügung, nicht den Betreuungskräften. Es wird keine Begründung für einen Ausschluss gespeichert. Der Vorschlag nennt keine Abwesenheitsgründe der Kolleginnen und Kollegen. Die Wünsche werden mit dem Kunden aufbewahrt und gelöscht.
