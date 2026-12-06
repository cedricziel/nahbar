# Design

## Statusmodell

Zwei Dinge haben einen Status, und sie wechseln unabhängig voneinander.

| Gegenstand                        | Status                 | Bedeutung                                                                             |
| --------------------------------- | ---------------------- | ------------------------------------------------------------------------------------- |
| Einsatz                           | `ungeprüft`, `geprüft` | Nicole hat Plan- und Ist-Zeit gesehen und den Einsatz freigegeben (Tagesprüfung)      |
| Leistungsnachweis (Kundin, Monat) | `offen`                | weder Monatsunterschrift noch Papiervermerk noch alle Einsätze einzeln unterschrieben |
|                                   | `freigegeben`          | die Kundin hat bestätigt (oder das Papier liegt vor)                                  |
|                                   | `gesperrt`             | Nicole hat den Monat zur Abrechnung freigegeben                                       |

`freigegeben` bedeutet also „die Kundin ist durch“, `gesperrt` „der Monat ist durch“. Die Monatsfreigabe der Teamleitung (S9) führt zu `gesperrt`, nicht zu `freigegeben`. Der Status `freigegeben` ist abgeleitet: Entsteht ein weiterer abgeschlossener Einsatz ohne Unterschrift, solange weder Monatsunterschrift noch Papiervermerk vorliegen, fällt er auf `offen` zurück. Gespeichert wird nur, was jemand getan hat (Unterschrift mit Zeitpunkt, Papiervermerk mit Person, Sperre mit Person).

## Verhältnis zu `einsatzkorrekturen`

Die Zeitkorrektur in der Tagesprüfung ist dieselbe Handlung wie „Tatsächliche Zeiten korrigieren“ und teilt deren Regeln und Audit-Einträge. Einziger Unterschied ist die Berechtigung: `einsatzkorrekturen` vergibt `einsaetze.korrigieren` an Büro und Pflegedienstleitung und ausdrücklich nicht an die Teamleitung. Nicole ist Teamleitung. Der Change vergibt deshalb „Leistungen prüfen und freigeben“ an die Teamleitung und lässt diese Berechtigung die Zeitkorrektur im eigenen Team abdecken, ohne `einsaetze.korrigieren` zu erweitern. Absage und Nachtrag bleiben bei `einsaetze.korrigieren`.

Diese Abstimmung ist offen: Gibt Matthias der Teamleitung später `einsaetze.korrigieren:team`, entfällt die Sonderregel. Beim Bau ist darauf zu achten, dass beide Wege dieselbe Korrekturfunktion aufrufen und nicht zwei Kopien entstehen.

## Bestehende Monate

Die Sperre und das Abrechnungstor gelten ab Einführung. Monate vor dem Einführungsmonat haben keine Monatsfreigabe und dürfen weiter abgerechnet werden. Der Bau bestimmt den Einführungsmonat beim Migrieren (für bestehende Mandanten der Monat nach der Migration, weil die Einsätze des laufenden Monats die Prüfung noch nicht kannten, für später angelegte Mandanten ihr Anlagemonat; gespeichert als `tenants.proof_gate_from`) und legt für frühere Monate keine Leistungsnachweise an. Entscheidung für Matthias: Soll ein Mandant frühere Monate nachträglich freigeben können, damit die Daten einheitlich sind? Dieser Change macht das nicht.

## Zusammenspiel mit `confirmUnsigned`

Die Rechnungsprüfung „Einsätze ohne Unterschrift“ (mit `confirmUnsigned`) bleibt unverändert. Sie wird für neue Monate bedeutungslos, weil eine Monatsfreigabe nur mit Unterschriften möglich ist. Sie greift weiter für Monate vor dem Einführungsmonat. Ein Rückbau ist ein Folge-Change.

## Sperre und gleichzeitige Änderungen

Jeder Weg, der einen Einsatz ändert, MUST die Sperre in derselben Transaktion prüfen, in der er den Einsatz sperrt (Zeilensperre wie beim Check-in). Sonst kann eine Offline-Erfassung zwischen der Prüfung der Monatsfreigabe und der Sperre eintreffen. Die Monatsfreigabe prüft und sperrt ebenfalls in einer Transaktion.

## Datenschutz und Aufbewahrung

- Die Unterschrift der Kundin ist ein Bild wie die Unterschrift beim Check-out und folgt derselben Aufbewahrung und denselben Betroffenenrechten (Auskunft, Löschung).
- Herkunft („Gerät der Betreuungskraft“, „App der Kundin“, „Papier“) ist nötig, um bei Streit zu belegen, wer wann unterschrieben hat. Standort wird dafür nicht erhoben.
- Der Papiervermerk speichert Person und Zeitpunkt, nicht das Papier selbst. Das Papier verbleibt beim Dienst gemäß dessen Aufbewahrungsfristen.
- Begründungen für Änderungen im gesperrten Monat sind Freitext des Büros und liegen im Audit-Protokoll mit dessen Aufbewahrung. Sie sollen keine Gesundheitsdaten nennen; die Maske weist darauf hin.

## Deployment

Eine Migration, keine Änderung am Hive-Compose-Stack, keine neuen Dienste. Die Migration legt keine Daten für frühere Monate an. Nach dem Deploy meldet der Orchestrator die URL.

## Offene Fragen

- Teilfreigabe je Kundin (Nicht-Ziel, aber erwartbar, sobald eine Kundin dauerhaft nicht unterschreibt).
- Gilt eine Monatsunterschrift weiter, wenn danach ein Einsatz des Monats korrigiert wird? Dieser Change lässt sie gelten, der Änderungsverlauf zeigt die Korrektur. Rechtlich ist ein Neuzeichnen denkbar.
- Reihenfolge mit dem Change `einsatzkorrekturen`: Dessen Backend ist gebaut, die Tasks sind nicht abgehakt. Beim Bau der Zeitkorrektur in der Tagesprüfung auf den aktuellen Stand achten.
