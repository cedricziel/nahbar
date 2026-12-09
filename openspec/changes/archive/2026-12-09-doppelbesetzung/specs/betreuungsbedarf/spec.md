# Spec Delta

## MODIFIED Requirements

### Requirement: Offener Betreuungsbedarf in der Planung

Die Planung MUST eine Liste „Offener Bedarf“ anbieten. Sie SHALL für eine wählbare Woche, vorgegeben die aktuelle, jeden aktiven Kunden mit Rhythmus zeigen, dessen Serien den Bedarf nicht decken. Bedarf und Planung MUST dafür auf eine Woche umgerechnet werden: Ein wöchentlicher Bedarf mit n Besuchen zählt n Besuche, ein 14-tägiger einen halben Besuch, jeweils mal Dauer in Minuten. Jede aktive Serie des Kunden, die in der Woche gilt, MUST mit ihrer Dauer zählen, eine 14-tägige Serie mit einem halben Besuch und der Hälfte ihrer Minuten, auch in einer Woche, in der sie nicht läuft. Ein Kunde SHALL offen sein, wenn weniger Besuche geplant sind als gebraucht oder, bei bekannter Dauer, weniger Minuten. Jeder Besuch MUST einzeln geplant sein: Eine längere Serie ersetzt keinen fehlenden Besuch, auch wenn ihre Minuten reichen. Eine Doppelbesetzung (dieselbe Serie mit zwei Kräften) MUST als ein Besuch mit ihrer Dauer zählen; braucht der Kunde zwei Kräfte, MUST nur eine Doppelbesetzung mit beiden Kräften zählen und eine Serie mit einer Kraft nicht. Einzelne Besuche ohne Serie und Abwesenheiten MUST die Deckung nicht ändern. Die Liste MUST je Kunde geplante und benötigte Besuche und Minuten je Woche zeigen und eine fehlende Dauer kennzeichnen. Sie MUST nach dem Anlegen, Ändern oder Beenden einer Serie den neuen Stand zeigen.

#### Scenario: Ungeplanter Kunde erscheint

- **WHEN** Nicole nach Matthias' Import den offenen Bedarf öffnet und für Renate Lange noch keine Serie besteht
- **THEN** steht Renate Lange in der Liste mit „0 von 2 Besuchen, 0 von 180 Minuten je Woche“

#### Scenario: 14-tägiger Bedarf zählt halb

- **WHEN** Werner Müller „14-tägig, je 180 Minuten“ braucht und Nicole für ihn eine 14-tägige Serie über 180 Minuten angelegt hat
- **THEN** fehlt Werner Müller im offenen Bedarf, in der Woche, in der die Serie läuft, und in der Woche dazwischen

#### Scenario: Teilweise gedeckter Bedarf

- **WHEN** Renate Lange „wöchentlich 2x, je 90 Minuten“ braucht und nur eine wöchentliche Serie über 90 Minuten hat
- **THEN** steht sie im offenen Bedarf mit „1 von 2 Besuchen, 90 von 180 Minuten je Woche“

#### Scenario: Zu kurze Serie

- **WHEN** Helga Schneider „wöchentlich 1x, je 120 Minuten“ braucht und ihre einzige Serie 90 Minuten dauert
- **THEN** steht sie im offenen Bedarf mit „1 von 1 Besuch, 90 von 120 Minuten je Woche“

#### Scenario: Liste aktualisiert sich

- **WHEN** Nicole für Renate Lange eine zweite wöchentliche Serie über 90 Minuten anlegt und danach die erste zum Monatsende beendet
- **THEN** verschwindet Renate Lange sofort aus dem offenen Bedarf und erscheint wieder, sobald Nicole eine Woche nach dem Monatsende wählt

#### Scenario: Bedarf ohne Dauer

- **WHEN** Hans Becker „14-tägig“ ohne Dauer braucht und keine Serie hat
- **THEN** steht er im offenen Bedarf mit „0 von 0,5 Besuchen je Woche“ und dem Hinweis „Dauer fehlt“

#### Scenario: Inaktive Kunden fehlen

- **WHEN** Gerda Schmidt einen Bedarf hat, aber pausiert ist, und Nicole den offenen Bedarf öffnet
- **THEN** fehlt Gerda Schmidt in der Liste

#### Scenario: Eine lange Serie ersetzt keine zwei Besuche

- **WHEN** Renate Lange „wöchentlich 2x, je 90 Minuten“ braucht und nur eine wöchentliche Serie über 180 Minuten hat
- **THEN** steht sie im offenen Bedarf mit „1 von 2 Besuchen, 180 von 180 Minuten je Woche“
