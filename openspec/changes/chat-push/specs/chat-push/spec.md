# Spec Delta

## Purpose

Mitarbeitende erfahren von Erwähnungen und Antworten im Chat, ohne die App zu öffnen und ohne dass Inhalte nach außen gelangen oder die Freizeit gestört wird.

## ADDED Requirements

### Requirement: Push bei Erwähnungen und Antworten

Das System SHALL einer Person auf jedem Gerät, auf dem sie Mitteilungen in der installierten Web-App erlaubt hat, eine Push-Mitteilung senden, wenn sie im Chat erwähnt wird oder eine Antwort auf ihre Nachricht erhält. Jede Person SHALL stattdessen alle Nachrichten wählen oder Push abschalten können. Das System MUST NOT eine Mitteilung für eigene, bereits gelesene oder im gerade geöffneten Raum angezeigte Nachrichten senden. In stummgeschalteten Räumen MUST es höchstens Erwähnungen und Antworten melden.

#### Scenario: Erwähnung

- **GIVEN** Petra hat Push erlaubt und keine Ruhezeit
- **WHEN** Kerstin sie in „Vertretung & Tausch“ erwähnt
- **THEN** erhält Petra eine Mitteilung, und ein Tipp darauf öffnet die Nachricht

#### Scenario: Nachricht ohne Erwähnung

- **GIVEN** Petra nutzt die Standardeinstellung
- **WHEN** Kerstin schreibt, ohne Petra zu erwähnen oder ihr zu antworten
- **THEN** erhält Petra keine Mitteilung

#### Scenario: Web-App nicht installiert

- **GIVEN** Petra nutzt Nahbar auf einem iPhone nur im Browser
- **WHEN** sie Mitteilungen einschalten will
- **THEN** erklärt die App, dass sie Nahbar zuerst zum Startbildschirm hinzufügen muss

#### Scenario: Push abgeschaltet

- **WHEN** Petra Push abgeschaltet hat und erwähnt wird
- **THEN** erhält sie keine Mitteilung, und die Erwähnung erscheint weiterhin im Chat

### Requirement: Mitteilung ohne Inhalt

Eine Mitteilung MUST nur Absender:in und Raum nennen. Sie MUST NOT den Text der Nachricht oder Angaben zu einem verknüpften Einsatz enthalten. Mandanten MUST den Raumnamen in Mitteilungen ausblenden können.

#### Scenario: Nachricht mit Kundenname

- **WHEN** Thomas Petra in einer Nachricht mit dem Namen einer Kundin erwähnt
- **THEN** zeigt der Sperrbildschirm nur, dass Thomas sie in diesem Raum erwähnt hat

#### Scenario: Raumname ausgeblendet

- **GIVEN** der Mandant blendet Raumnamen in Mitteilungen aus
- **WHEN** Thomas Petra erwähnt
- **THEN** nennt die Mitteilung Thomas, aber keinen Raum

### Requirement: Ruhezeiten

Das System SHALL je Mandant eine Ruhezeit mit Beginn, Ende und der Wahl „Tage ohne Einsatz“ führen. Jede Person SHALL ihre Ruhezeit verlängern, aber MUST NOT die Vorgabe verkürzen können. Es gilt stets die Vereinigung beider Zeiten, auch wenn der Mandant seine Vorgabe später ändert. Während der Ruhezeit MUST das System keine Mitteilung senden; die Nachricht selbst erscheint sofort im Chat. Nach dem Ende MUST es höchstens eine Zusammenfassung mit der Zahl der noch ungelesenen Erwähnungen und Antworten senden. „Tage ohne Einsatz“ MUST nur für Personen gelten, die in den letzten oder nächsten 28 Tagen einen Einsatz haben.

#### Scenario: Erwähnung in der Nacht

- **GIVEN** eine Ruhezeit von 20:00 bis 06:00 Uhr
- **WHEN** Petra um 22:00 Uhr und um 23:00 Uhr erwähnt wird
- **THEN** erhält sie nachts keine Mitteilung und um 06:00 Uhr eine Zusammenfassung mit der Zahl 2

#### Scenario: Vor dem Ende gelesen

- **WHEN** Petra alle Erwähnungen vor 06:00 Uhr im Chat liest
- **THEN** erhält sie keine Zusammenfassung

#### Scenario: Freier Tag

- **GIVEN** „Tage ohne Einsatz“ ist eingeschaltet und Petra hat heute keinen Einsatz
- **WHEN** sie um 11:00 Uhr erwähnt wird
- **THEN** erhält sie heute keine Mitteilung

#### Scenario: Büro ohne Einsätze

- **GIVEN** „Tage ohne Einsatz“ ist eingeschaltet und Matthias hat in den letzten und nächsten 28 Tagen keinen Einsatz
- **WHEN** er um 11:00 Uhr erwähnt wird
- **THEN** erhält er sofort eine Mitteilung

#### Scenario: Eigene Ruhezeit

- **GIVEN** die Vorgabe 20:00 bis 06:00 Uhr
- **WHEN** Petra 18:00 bis 07:00 Uhr einstellt
- **THEN** gilt für sie diese längere Ruhezeit; eine kürzere lehnt das System ab

### Requirement: Mitteilungen enden mit dem Zugang

Das System MUST Mitteilungen an ein Gerät sofort beenden, wenn sich die Person dort von Hand abmeldet, eine berechtigte Person das Gerät entfernt oder der Zugang gesperrt wird. Das MUST auch bei Mandanten ohne Gerätefreigabe gelten. Eine Abmeldung wegen Inaktivität MUST Mitteilungen nicht beenden; ein Tipp darauf MUST dann zuerst zur Anmeldung und danach zur Nachricht führen. Meldet sich eine andere Person am Gerät an, MUST es keine Mitteilungen der vorigen mehr erhalten. Verliert eine Person den Zugriff auf einen Raum, MUST sie keine Mitteilungen mehr daraus erhalten.

#### Scenario: Gerät entfernt

- **WHEN** Nicole Petras altes Telefon aus der Geräteliste entfernt
- **THEN** erhält dieses Telefon keine Mitteilungen mehr

#### Scenario: Abmeldung wegen Inaktivität

- **GIVEN** die App hat Petra nach 15 Minuten ohne Eingabe abgemeldet
- **WHEN** sie erwähnt wird und auf die Mitteilung tippt
- **THEN** meldet sie sich an und sieht danach die Nachricht

#### Scenario: Mandant ohne Gerätefreigabe

- **WHEN** Petra sich bei einem Mandanten ohne Gerätefreigabe von Hand abmeldet
- **THEN** erhält ihr Telefon keine Mitteilungen mehr

#### Scenario: Aus dem Raum entfernt

- **WHEN** Petra aus „Frühdienst“ entfernt wird und dort jemand schreibt
- **THEN** erhält sie keine Mitteilung
