# Spec Delta

## Purpose

Die Kundin bestätigt die geleisteten Einsätze, die Teamleitung prüft sie am Folgetag, und der Monat wird erst abgerechnet, wenn alles geprüft und unterschrieben ist. Danach ist er gesperrt.

Begriffe: Die **Einsatzunterschrift** ist die Unterschrift der Kundin unter einem einzelnen Einsatz, die **Monatsunterschrift** die unter dem Leistungsnachweis eines Monats. Der Leistungsnachweis einer Kundin für einen Monat hat den Status `offen`, `freigegeben` (die Kundin hat bestätigt) oder `gesperrt` (Nicole hat den Monat zur Abrechnung freigegeben). Ein Einsatz hat den Prüfstatus `ungeprüft` oder `geprüft`. Zeitkorrekturen folgen den Regeln des Changes `einsatzkorrekturen`.

## ADDED Requirements

### Requirement: Unterschrift der Kundin je Einsatz

Das System MUST einer Kundin erlauben, jeden abgeschlossenen Einsatz ihres eigenen Kontos in der App jederzeit zu unterschreiben, auch Wochen nach dem Einsatz, solange der Monat des Einsatzes nicht gesperrt ist. Das System MUST Zeitpunkt und Herkunft der Unterschrift speichern. Eine bereits beim Check-out erfasste Unterschrift MUST unverändert bleiben. Einsätze anderer Kundinnen und Einsätze, die nicht abgeschlossen sind, MUST das System ablehnen.

#### Scenario: Frau Meier unterschreibt einen Einsatz

- **Story:** S7 AK1
- **GIVEN** Petra hat am Dienstag einen Einsatz bei Frau Meier abgeschlossen, ohne dass unterschrieben wurde
- **WHEN** Frau Meier den Einsatz in der App unterschreibt
- **THEN** zeigt der Einsatz die Unterschrift mit Zeitpunkt und dem Vermerk „in der App der Kundin“, und der Einsatz zählt als unterschrieben

#### Scenario: Nachträgliche Unterschrift

- **Story:** S7 AK1
- **GIVEN** ein Einsatz von Frau Meier aus der ersten Novemberwoche ist ohne Unterschrift, der November ist noch nicht gesperrt
- **WHEN** Frau Meier ihn am 20. November unterschreibt
- **THEN** speichert das System die Unterschrift mit dem Zeitpunkt vom 20. November

#### Scenario: Einsatz noch nicht abgeschlossen

- **Story:** S7 AK1
- **GIVEN** ein Einsatz von Frau Meier steht auf `planned`
- **WHEN** Frau Meier ihn unterschreiben will
- **THEN** antwortet das System mit `409` und deutscher Meldung, und der Einsatz bleibt unverändert

#### Scenario: Einsatz einer anderen Kundin

- **Story:** S7 AK1
- **WHEN** Frau Meier den Einsatz einer anderen Kundin unterschreiben will
- **THEN** antwortet das System mit `403`, und der Einsatz bleibt unverändert

### Requirement: Leistungsnachweis mit Status

Das System MUST für jede Kundin und jeden Monat mit abgeschlossenen Einsätzen den Leistungsnachweis mit Status `offen`, `freigegeben` oder `gesperrt` führen. Der Status MUST `freigegeben` sein, sobald eine der folgenden Bedingungen gilt: die Kundin hat den Leistungsnachweis des Monats unterschrieben (Monatsunterschrift), alle abgeschlossenen Einsätze des Monats sind einzeln unterschrieben, oder Nicole hat die Unterschrift auf Papier vermerkt. Andernfalls MUST er `offen` sein. Der Status `gesperrt` MUST nur die Monatsfreigabe setzen.

#### Scenario: Monatsunterschrift

- **Story:** S7 AK2
- **GIVEN** Frau Meier hat im November vier abgeschlossene Einsätze, von denen keiner unterschrieben ist
- **WHEN** Frau Meier den Leistungsnachweis für November in der App unterschreibt
- **THEN** hat ihr Leistungsnachweis für November den Status `freigegeben`, mit Zeitpunkt der Unterschrift

#### Scenario: Alle Einsätze einzeln unterschrieben

- **Story:** S7 AK2
- **GIVEN** Frau Meier hat im November vier abgeschlossene Einsätze und hat drei davon unterschrieben
- **WHEN** sie den vierten Einsatz unterschreibt
- **THEN** wechselt ihr Leistungsnachweis für November von `offen` auf `freigegeben`, ohne dass eine Monatsunterschrift nötig ist

#### Scenario: Unterschrift fehlt

- **Story:** S7 AK2
- **GIVEN** Frau Meier hat im November vier abgeschlossene Einsätze, drei davon unterschrieben, und keine Monatsunterschrift oder Papiermarkierung
- **WHEN** Nicole den Leistungsnachweis abruft
- **THEN** hat er den Status `offen`

### Requirement: Unterschrift auf Papier vermerken

Das System MUST Zugängen mit der Berechtigung „Leistungen prüfen und freigeben“ erlauben, für eine Kundin und einen Monat „Unterschrift liegt in Papierform vor“ zu vermerken. Der Vermerk MUST den Leistungsnachweis auf `freigegeben` setzen und mit Person, Kundin, Monat und Zeitpunkt im Audit-Protokoll stehen. Vor der Monatsfreigabe MUST sich der Vermerk zurücknehmen lassen, ebenfalls mit Eintrag im Audit-Protokoll. Ein Zugang ohne die Berechtigung MUST das System mit `403` abweisen.

#### Scenario: Nicole vermerkt Papier

- **Story:** S7 AK3
- **GIVEN** Frau Meiers Leistungsnachweis für November ist `offen`
- **WHEN** Nicole „Unterschrift liegt in Papierform vor“ für Frau Meier und November vermerkt
- **THEN** hat der Leistungsnachweis den Status `freigegeben`, und das Audit-Protokoll enthält einen Eintrag mit Nicole, Frau Meier, November und dem Zeitpunkt

#### Scenario: Papiervermerk zurücknehmen

- **Story:** S7 AK3
- **GIVEN** Nicole hat für Frau Meier und November Papier vermerkt, und der November ist nicht gesperrt
- **WHEN** Nicole den Vermerk zurücknimmt
- **THEN** ist der Status wieder `offen`, und das Audit-Protokoll enthält die Rücknahme

#### Scenario: Betreuungskraft vermerkt Papier

- **Story:** S7 AK3
- **WHEN** Petra „Unterschrift liegt in Papierform vor“ für Frau Meier vermerken will
- **THEN** antwortet das System mit `403`, und der Status bleibt unverändert

### Requirement: Übersicht fehlender Unterschriften

Das System MUST Zugängen mit der Berechtigung „Leistungen prüfen und freigeben“ für einen Monat zeigen, bei welchen Kundinnen im eigenen Umfang Unterschriften fehlen: je Kundin den Status des Leistungsnachweises, die Zahl der abgeschlossenen Einsätze ohne Einsatzunterschrift und deren Daten. Kundinnen mit Status `freigegeben` oder `gesperrt` MUST nicht als fehlend erscheinen. Zugänge ohne die Berechtigung MUST das System mit `403` abweisen.

#### Scenario: Nicole sieht fehlende Unterschriften

- **Story:** S7 AK4
- **GIVEN** im Team von Nicole hat Frau Meier im November zwei Einsätze ohne Unterschrift und keine Monatsunterschrift, eine andere Kundin hat alle Einsätze unterschrieben
- **WHEN** Nicole die Übersicht für November öffnet
- **THEN** steht Frau Meier mit Status `offen`, zwei Einsätzen ohne Unterschrift und deren Daten in der Liste, die andere Kundin steht nicht darin

#### Scenario: Papier zählt als unterschrieben

- **Story:** S7 AK4
- **GIVEN** Nicole hat für Frau Meier und November Papier vermerkt
- **WHEN** Nicole die Übersicht für November öffnet
- **THEN** steht Frau Meier nicht in der Liste der fehlenden Unterschriften

#### Scenario: Kundin öffnet die Übersicht

- **Story:** S7 AK4
- **WHEN** Frau Meier die Übersicht fehlender Unterschriften abruft
- **THEN** antwortet das System mit `403`

### Requirement: Berechtigung zum Prüfen und Freigeben

Das System MUST die Tagesprüfung, die Monatsfreigabe, die Papiermarkierung und die Übersicht fehlender Unterschriften nur Zugängen mit der Berechtigung „Leistungen prüfen und freigeben“ erlauben. Büro und Pflegedienstleitung MUST sie für alle Einsätze, die Teamleitung nur für Einsätze ihres Teams haben. Betreuungskräfte und Kunden MUST sie nicht haben.

#### Scenario: Betreuungskraft prüft Einsätze

- **Story:** S8 AK3
- **WHEN** Petra einen Einsatz zur Abrechnung freigeben will
- **THEN** antwortet das System mit `403`, und der Prüfstatus bleibt `ungeprüft`

#### Scenario: Nicole prüft Einsätze eines anderen Teams

- **Story:** S8 AK3
- **GIVEN** ein Einsatz gehört zu einer Betreuungskraft eines anderen Teams
- **WHEN** Nicole ihn freigeben will
- **THEN** antwortet das System mit `404`, und der Prüfstatus bleibt `ungeprüft`

### Requirement: Tagesprüfung

Das System MUST Zugängen mit der Berechtigung „Leistungen prüfen und freigeben“ für einen Tag, standardmäßig den Vortag, alle Einsätze ihres Umfangs mit Kunde, Betreuungskraft, Status, geplantem Beginn und Ende, tatsächlichem Beginn und Ende und Prüfstatus zeigen. Das System MUST Einsätze hervorheben, deren tatsächliche Dauer um mehr als 30 Minuten von der geplanten abweicht, und Einsätze, die abgesagt wurden oder nicht stattgefunden haben, sowie den zu ihnen erfassten Kommentar. Abgeschlossene, abgesagte und nicht stattgefundene Einsätze MUST sich einzeln oder gesammelt freigeben lassen. Die Freigabe MUST den Prüfstatus auf `geprüft` setzen und Person und Zeitpunkt speichern. Einsätze, die noch laufen oder geplant sind, MUST das System ablehnen. Bei einer Sammelfreigabe MUST jeder Einsatz für sich freigegeben oder abgelehnt werden, und das Ergebnis MUST je abgelehntem Einsatz den Grund nennen.

#### Scenario: Einsätze des Vortags mit Plan und Ist

- **Story:** S8 AK1
- **GIVEN** Petra hatte gestern drei Einsätze im Team von Nicole, geplant 09:00 bis 10:00, tatsächlich 09:05 bis 10:10
- **WHEN** Nicole die Tagesprüfung öffnet
- **THEN** listet sie die drei Einsätze mit Kunde, Plan 09:00 bis 10:00, Ist 09:05 bis 10:10 und Prüfstatus `ungeprüft`, und Einsätze anderer Teams fehlen

#### Scenario: Abweichung hervorgehoben

- **Story:** S8 AK2
- **GIVEN** gestern dauerte ein Einsatz geplant 60 Minuten, tatsächlich 105 Minuten, ein zweiter tatsächlich 70 Minuten, und ein dritter wurde von Frau Meier abgesagt
- **WHEN** Nicole die Tagesprüfung öffnet
- **THEN** sind der Einsatz mit 105 Minuten und der abgesagte Einsatz als abweichend hervorgehoben mit ihrem Kommentar, der Einsatz mit 70 Minuten nicht

#### Scenario: Einsatz einzeln freigeben

- **Story:** S8 AK3
- **GIVEN** ein Einsatz von gestern ist abgeschlossen und `ungeprüft`
- **WHEN** Nicole ihn freigibt
- **THEN** ist sein Prüfstatus `geprüft` mit Nicole und dem Zeitpunkt, und das Audit-Protokoll enthält die Freigabe

#### Scenario: Einsätze gesammelt freigeben

- **Story:** S8 AK3
- **GIVEN** gestern gab es drei abgeschlossene Einsätze und einen, der noch läuft
- **WHEN** Nicole alle vier gesammelt freigibt
- **THEN** sind die drei abgeschlossenen Einsätze `geprüft`, der laufende bleibt `ungeprüft`, und das Ergebnis nennt für ihn den Grund „Einsatz ist noch nicht abgeschlossen“

#### Scenario: Geplanter Einsatz freigeben

- **Story:** S8 AK3
- **GIVEN** ein Einsatz steht auf `planned`
- **WHEN** Nicole ihn freigeben will
- **THEN** antwortet das System mit `409` und deutscher Meldung, und der Prüfstatus bleibt `ungeprüft`

### Requirement: Zeiten in der Tagesprüfung korrigieren

Das System MUST Zugängen mit der Berechtigung „Leistungen prüfen und freigeben“ erlauben, die tatsächlichen Zeiten von Einsätzen ihres Umfangs in der Tagesprüfung zu korrigieren, mit denselben Regeln wie die Zeitkorrektur aus `einsatzkorrekturen`: Grund ist Pflicht, Ende nach Beginn, nicht in der Zukunft, höchstens 24 Stunden, abgerechnete Einsätze bleiben unverändert (`409`). Jede Korrektur MUST mit alten und neuen Zeiten, Grund und Person im Audit-Protokoll stehen. Ein geprüfter Einsatz MUST nach einer Korrektur wieder `ungeprüft` sein.

#### Scenario: Nicole korrigiert das Ende

- **Story:** S8 AK4
- **GIVEN** Petras Einsatz von gestern endet laut Check-out um 10:30
- **WHEN** Nicole das Ende mit dem Grund „Check-out zu spät gedrückt, Einsatz endete 10:00“ auf 10:00 setzt
- **THEN** gilt für Abrechnung und Leistungsnachweis das Ende 10:00, und das Audit-Protokoll enthält Nicole, altes Ende 10:30, neues Ende 10:00 und den Grund

#### Scenario: Korrektur ohne Grund

- **Story:** S8 AK4
- **WHEN** Nicole ein Ende ohne Grund ändert
- **THEN** antwortet das System mit `400` und deutscher Meldung, und die Zeiten bleiben unverändert

#### Scenario: Korrektur nach der Prüfung

- **Story:** S8 AK4
- **GIVEN** Nicole hat einen Einsatz freigegeben
- **WHEN** das Büro dessen Zeiten mit Grund korrigiert
- **THEN** ist der Prüfstatus wieder `ungeprüft`

### Requirement: Übersicht des Vormonats

Das System MUST Zugängen mit der Berechtigung „Leistungen prüfen und freigeben“ für einen Monat, standardmäßig den Vormonat, alle Einsätze ihres Umfangs mit der Zahl der Einsätze insgesamt, geprüft, ungeprüft und ohne Unterschrift sowie je Kundin den Status des Leistungsnachweises zeigen.

#### Scenario: Übersicht Anfang Dezember

- **Story:** S9 AK1
- **GIVEN** im Team von Nicole gab es im November 40 Einsätze, davon 38 geprüft, und bei Frau Meier fehlen zwei Einsatzunterschriften
- **WHEN** Nicole am 3. Dezember die Monatsfreigabe öffnet
- **THEN** zeigt sie den November mit 40 Einsätzen, 38 geprüft, 2 ungeprüft und den Leistungsnachweis von Frau Meier mit Status `offen`

### Requirement: Monatsfreigabe

Das System MUST einen Monat nur freigeben, wenn im Umfang der Freigebenden jeder Einsatz des Monats `geprüft` ist, kein Einsatz mehr `planned` oder `in_progress` ist und jeder Leistungsnachweis den Status `freigegeben` hat. Andernfalls MUST das System die Freigabe mit `409` und deutscher Meldung ablehnen, nichts sperren und das Offene nennen: je Einsatz, der nicht geprüft oder nicht abgeschlossen ist, Kunde und Datum, und je Kundin ohne Unterschrift den Namen. Bei erfolgreicher Freigabe MUST das System alle Leistungsnachweise des Monats auf `gesperrt` setzen und Person und Zeitpunkt im Audit-Protokoll festhalten.

#### Scenario: Freigabe mit Offenem

- **Story:** S9 AK2, S7 AK2
- **GIVEN** im November ist bei Frau Meier ein Einsatz vom 12. November ungeprüft, und ihr Leistungsnachweis ist `offen`
- **WHEN** Nicole den November freigeben will
- **THEN** antwortet das System mit `409`, nennt den Einsatz vom 12. November bei Frau Meier und ihre fehlende Unterschrift, und kein Leistungsnachweis ist gesperrt

#### Scenario: Alles geprüft und unterschrieben

- **Story:** S9 AK2
- **GIVEN** im November sind alle Einsätze des Teams `geprüft`, Frau Meier hat unterschrieben und die übrigen Unterschriften liegen vor
- **WHEN** Nicole den November freigibt
- **THEN** haben alle Leistungsnachweise des Teams für November den Status `gesperrt`, und das Audit-Protokoll enthält die Freigabe mit Nicole und dem Zeitpunkt

### Requirement: Sperre eines freigegebenen Monats

Das System MUST Einsätze eines gesperrten Monats gegen Änderungen schützen: Check-in und Check-out, Zeitkorrektur, Absage, Nachtrag, Umplanung, Anhänge und Einsatzunterschriften. Zugänge mit der Berechtigung „Leistungen prüfen und freigeben“ MUST einen solchen Einsatz nur ändern dürfen, wenn sie eine ausdrückliche Begründung für die Änderung im gesperrten Monat angeben; ohne sie MUST das System mit `409` und deutscher Meldung ablehnen. Die Begründung MUST mit der Änderung im Audit-Protokoll stehen. Alle anderen Zugänge, auch Kundinnen und Betreuungskräfte, MUST das System ablehnen. Der Status MUST `gesperrt` bleiben.

#### Scenario: Änderung ohne Begründung

- **Story:** S9 AK3
- **GIVEN** der November ist gesperrt
- **WHEN** Nicole das Ende eines Einsatzes vom 12. November ändert, ohne eine Begründung für den gesperrten Monat anzugeben
- **THEN** antwortet das System mit `409` und der Meldung, dass der Monat gesperrt ist, und der Einsatz bleibt unverändert

#### Scenario: Änderung mit Begründung

- **Story:** S9 AK3
- **GIVEN** der November ist gesperrt und noch nicht abgerechnet
- **WHEN** Nicole das Ende eines Einsatzes vom 12. November mit dem Grund „Uhrzeit falsch erfasst“ und der Begründung „Kundin hat den Fehler nach der Freigabe gemeldet“ ändert
- **THEN** gilt das neue Ende, der Leistungsnachweis bleibt `gesperrt`, und das Audit-Protokoll enthält die Änderung mit beiden Texten

#### Scenario: Kundin und Betreuungskraft im gesperrten Monat

- **Story:** S9 AK3
- **GIVEN** der November ist gesperrt
- **WHEN** Frau Meier einen Einsatz vom 12. November unterschreiben will oder Petra für ihn eine nachgereichte Erfassung sendet
- **THEN** antwortet das System jeweils mit `409` und dem Grund `locked`, und die Einsätze bleiben unverändert

### Requirement: Freigabe als Voraussetzung der Abrechnung

Das System MUST das Ausstellen einer Rechnung, die Einsätze eines nicht gesperrten Monats enthält, mit `409`, dem Grund `month_not_released` und deutscher Meldung ablehnen. Dafür MUST es keine Bestätigung geben, im Unterschied zu nicht unterschriebenen Einsätzen. Für Einsätze eines gesperrten Monats und für Monate vor dem Einführungsmonat dieser Funktion MUST das Ausstellen wie bisher möglich sein.

#### Scenario: Rechnung vor der Monatsfreigabe

- **Story:** S7 AK2
- **GIVEN** der November ist nicht gesperrt und Matthias hat für Frau Meier einen Entwurf mit Einsätzen aus dem November
- **WHEN** Matthias den Entwurf ausstellen will, auch mit Bestätigung der fehlenden Unterschriften
- **THEN** antwortet das System mit `409` und dem Grund `month_not_released`, und der Entwurf bleibt ein Entwurf

#### Scenario: Rechnung nach der Monatsfreigabe

- **Story:** S9 AK2
- **GIVEN** der November ist gesperrt und Matthias hat für Frau Meier einen Entwurf mit Einsätzen aus dem November
- **WHEN** Matthias den Entwurf ausstellt
- **THEN** ist die Rechnung ausgestellt

#### Scenario: Monat vor der Einführung

- **GIVEN** die Funktion wurde im Dezember eingeführt und Matthias hat für Frau Meier einen Entwurf mit Einsätzen aus dem Oktober
- **WHEN** Matthias den Entwurf ausstellt
- **THEN** ist die Rechnung ausgestellt, ohne dass der Oktober freigegeben sein muss
