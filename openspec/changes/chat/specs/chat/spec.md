# Spec Delta

## Purpose

Mitarbeitende eines Mandanten sprechen sich in dauerhaften Räumen ab, in denen sie ohne Einladung dabei sind, im Büro und unterwegs.

## ADDED Requirements

### Requirement: Räume mit automatischer Mitgliedschaft

Das System SHALL Räume mit Name, Zweck und Mitgliedschaft in einer flachen Liste führen. Die Mitgliedschaft MUST genau eine von drei Arten haben: alle Mitarbeitenden, bestimmte Rollen oder bestimmte Personen. Mitglieder MUST ohne Einladung und ohne Beitritt dabei sein und den gesamten bisherigen Verlauf sehen, auch wenn sie später hinzukommen. Als Mitarbeitende gelten aktive Zugänge der Art `personal`, deren Austrittsdatum nicht überschritten ist. Lesen und Schreiben setzt die Berechtigung `chat.nutzen` voraus, die alle Systemrollen des Personals haben; bestehende eigene Rollen der Art `personal` MUST sie bei der Einführung erhalten. Bei „alle Mitarbeitenden“ und „bestimmte Rollen“ MUST die Mitgliedschaft neuen, geänderten und gesperrten Zugängen sofort folgen. Mitglieder können einen Raum stummschalten, aber nicht verlassen. Jeder Mandant MUST einen Raum „Allgemein“ für alle Mitarbeitenden haben. Jedes Mitglied SHALL sehen können, wer im Raum ist. Zugänge und Rollen der Art `kunde` MUST NOT Mitglied sein, zur Wahl stehen oder eine Berechtigung des Moduls `chat` erhalten. Räume, Nachrichten, Erwähnungen und Einsatzverweise eines anderen Mandanten MUST wie nicht vorhanden wirken.

#### Scenario: Neue Mitarbeiterin ist sofort dabei

- **GIVEN** der Raum „Allgemein“ für alle Mitarbeitenden
- **WHEN** Petra einen neuen Zugang als Betreuungskraft erhält und die App öffnet
- **THEN** sieht sie „Allgemein“ mit dem bisherigen Verlauf, ohne eingeladen worden zu sein

#### Scenario: Raum für eine Rolle
- **Story:** S22 AK1

- **GIVEN** ein Raum für die Rolle Teamleitung
- **WHEN** Nicole die Rolle Teamleitung verliert
- **THEN** sieht sie den Raum nicht mehr und kann seine Nachrichten nicht abrufen

#### Scenario: Gesperrter Zugang

- **WHEN** der Zugang eines Mitglieds gesperrt wird
- **THEN** kann diese Person keinen Raum mehr lesen, und ihre bisherigen Nachrichten bleiben sichtbar

#### Scenario: Kunde ruft den Chat auf

- **WHEN** ein Zugang eines Kunden Räume oder Nachrichten abruft
- **THEN** verweigert das System den Zugriff

#### Scenario: Anderer Mandant

- **WHEN** Petra einen Raum oder eine Nachricht eines anderen Mandanten über deren Kennung abruft
- **THEN** antwortet das System mit 404

#### Scenario: Eigene Rolle des Mandanten

- **GIVEN** Thomas hat nur eine vor der Einführung angelegte eigene Rolle der Art `personal`
- **WHEN** der Chat eingeführt ist und er die App öffnet
- **THEN** sieht er „Allgemein“ und kann dort schreiben

#### Scenario: Später hinzugefügt

- **WHEN** Nicole Aylin zum bestehenden Raum „Frühdienst“ hinzufügt
- **THEN** sieht Aylin auch die Nachrichten von vor ihrer Aufnahme

### Requirement: Räume anlegen und verwalten

Das System SHALL Zugängen mit der Berechtigung, Räume zu verwalten, erlauben, Räume anzulegen, umzubenennen, ihre Mitgliedschaft zu ändern und sie zu archivieren. Admin, Geschäftsführung, Verwaltung, Pflegedienstleitung und Teamleitung MUST diese Berechtigung standardmäßig haben. Beim Anlegen MUST das System alle Mitarbeitenden, bestimmte Rollen oder einzeln ausgewählte Personen anbieten und MUST NOT Teams anbieten. Bei ausgewählten Personen MUST die anlegende Person selbst Mitglied sein. Der Dialog MUST vor dem Anlegen die Zahl der Mitglieder zeigen. Die Berechtigung allein MUST NOT das Lesen eines Raums erlauben, in dem die Person nicht Mitglied ist. Von Räumen, in denen sie nicht Mitglied sind, sehen Verwaltende nur Name, Art und Mitgliederzahl und MUST sie nicht ändern können. Ausnahme: Hat ein Raum kein Mitglied mit dieser Berechtigung mehr, SHALL eine andere berechtigte Person ihn übernehmen können. Sie wird zusätzlich Mitglied; Art und Auswahl der Mitgliedschaft bleiben, bis jemand die Art ändert. Hinzugefügte und entfernte Personen, eine geänderte Art der Mitgliedschaft und eine Übernahme MUST im Raum mit Person und Zeitpunkt vermerkt sein. Ausgewählte Personen, die gerade nicht teilnehmen können, etwa mit gesperrtem Zugang, MUST ein Mitglied mit der Berechtigung, Räume zu verwalten, in der Mitgliederliste gekennzeichnet sehen und entfernen können; ein Speichern der Auswahl ohne sie entfernt sie. Dasselbe MUST für eine Person gelten, die einen Raum für Rollen übernommen hat und keine seiner Rollen trägt. Ein archivierter Raum MUST lesbar bleiben und keine neuen Nachrichten annehmen; Name, Zweck und Mitgliedschaft MUST sich nicht mehr ändern lassen, eine Übernahme bleibt möglich. „Allgemein“ lässt sich nicht archivieren, behält seinen Namen und bleibt für alle Mitarbeitenden.

#### Scenario: Raum mit ausgewählten Personen
- **Story:** S22 AK1

- **WHEN** Nicole den Raum „Frühdienst“ anlegt und Petra und Thomas auswählt
- **THEN** sind Nicole, Petra und Thomas sofort dabei, und andere Mitarbeitende ohne die Berechtigung, Räume zu verwalten, sehen den Raum nicht

#### Scenario: Neue Mitarbeiterin und ausgewählte Personen

- **GIVEN** der Raum „Frühdienst“ mit ausgewählten Personen
- **WHEN** eine neue Betreuungskraft ihren Zugang erhält
- **THEN** ist sie nicht in „Frühdienst“, bis jemand sie hinzufügt

#### Scenario: Keine Teams zur Auswahl
- **Story:** S22 AK1

- **WHEN** Nicole den Dialog „Neuer Raum“ öffnet
- **THEN** kann sie alle Mitarbeitenden, bestimmte Rollen oder bestimmte Personen wählen, aber kein Team

#### Scenario: Betreuungskraft legt einen Raum an
- **Story:** S22 AK1

- **WHEN** Petra ohne die Berechtigung einen Raum anlegen will
- **THEN** zeigt die App die Aktion nicht, und das System lehnt eine direkte Anfrage ab

#### Scenario: Verwalten ohne Mitgliedschaft
- **Story:** S22 AK2

- **GIVEN** ein Raum mit ausgewählten Personen, in dem die Verwaltung nicht Mitglied ist
- **WHEN** die Verwaltung seine Nachrichten abruft oder seine Mitgliedschaft ändern will
- **THEN** verweigert das System beides

#### Scenario: Raum für alle öffnen
- **Story:** S22 AK2

- **WHEN** Nicole „Frühdienst“ von ausgewählten Personen auf alle Mitarbeitenden umstellt
- **THEN** weist die App vorher darauf hin, dass alle den bisherigen Verlauf sehen, und der Raum vermerkt danach Nicole und den Zeitpunkt

#### Scenario: Raum ohne Verwaltende
- **Story:** S22 AK2

- **GIVEN** Nicole war als Einzige in „Frühdienst“ berechtigt, Räume zu verwalten, und ihr Zugang ist gesperrt
- **WHEN** die Pflegedienstleitung den Raum übernimmt
- **THEN** ist sie Mitglied, und der Raum vermerkt die Übernahme

#### Scenario: Archivierter Raum
- **Story:** S22 AK2

- **WHEN** ein Mitglied in einem archivierten Raum schreiben will
- **THEN** lehnt das System die Nachricht ab, und der Verlauf bleibt lesbar

### Requirement: Nachrichten schreiben

Das System SHALL Mitgliedern erlauben, Textnachrichten zu schreiben, auf eine Nachricht zu antworten, mit Emojis zu reagieren und Mitglieder des Raums zu erwähnen. Antworten MUST bei ihrer Ausgangsnachricht stehen und nicht im Verlauf des Raums; auf eine Antwort lässt sich nicht erneut antworten. Reagieren MUST mit einem der Emojis möglich sein, die die App anbietet. Eine Erwähnung MUST ein Mitglied des Raums nennen, höchstens 50 je Nachricht, und MUST NOT mit dem Namen, sondern nur mit ihrer Stelle im Text gespeichert werden; angezeigt wird der aktuelle Name oder das Pseudonym der Person. Das System MUST NOT Nachrichten wegen ihres Inhalts ablehnen oder davor warnen. Eine Nachricht MUST Text oder einen Einsatzverweis haben. Ein Text MUST höchstens 4000 Zeichen lang sein und darf nur das Nullzeichen nicht enthalten. Jede Nachricht MUST eine Kennung tragen, die das sendende Gerät wählt und die unter allen Einträgen eines Raums, Vermerken eingeschlossen, nur einmal vorkommt. Erneutes Senden mit derselben Kennung MUST dieselbe Nachricht bestätigen, ohne eine zweite anzulegen, auch wenn der Raum inzwischen archiviert ist. Eine Kennung, die für jemand anderen oder an anderer Stelle vergeben ist oder einen anderen Datensatz bezeichnet, MUST abgelehnt werden, ohne etwas darüber zu verraten. Im Zugriffsprotokoll MUST eine Nachrichtenkennung, die zugleich einen anderen Datensatz bezeichnet, nichts ausblenden. Die Antwort auf das Senden MUST nur Kennung und Zeitpunkt enthalten.

#### Scenario: Antwort auf das Senden geht verloren
- **Story:** S23 AK1

- **WHEN** die App Petras Nachricht mit derselben Kennung ein zweites Mal sendet
- **THEN** steht die Nachricht einmal im Raum, und das System bestätigt sie erneut

#### Scenario: Antwort auf eine Nachricht
- **Story:** S23 AK1

- **WHEN** Petra auf Aylins Nachricht antwortet
- **THEN** steht die Antwort unter Aylins Nachricht, und der Raum zeigt dort die Zahl der Antworten

#### Scenario: Reaktion zurücknehmen
- **Story:** S23 AK1

- **WHEN** Petra dieselbe Reaktion zweimal auf eine Nachricht setzt
- **THEN** ist ihre Reaktion wieder entfernt

#### Scenario: Kundenname in einer Nachricht

- **WHEN** Thomas eine Nachricht mit dem Namen einer Kundin sendet
- **THEN** erscheint die Nachricht unverändert und ohne Warnung

### Requirement: Verweis auf einen Einsatz

Das System SHALL Mitgliedern erlauben, einen veröffentlichten Einsatz, den sie selbst sehen dürfen, mit einer Nachricht zu verknüpfen. Ein Einsatz, der noch neu geplant werden muss, MUST NOT verknüpft werden. Alle Mitglieder sehen Tag, Uhrzeit und Leistung zum Zeitpunkt des Sendens. Kunde und Anschrift MUST nur Personen sehen, die den Einsatz öffnen dürfen. Eine Absprache im Chat MUST den Dienstplan nicht ändern.

#### Scenario: Mitglied ohne Zugriff auf den Einsatz

- **GIVEN** Aylin hat ihren Einsatz am Donnerstag verknüpft
- **WHEN** Petra, die den Einsatz nicht öffnen darf, die Nachricht liest
- **THEN** sieht sie Tag, Uhrzeit und Leistung, aber weder Kunde noch Anschrift

#### Scenario: Entwurf verknüpfen

- **WHEN** Nicole einen Einsatz im Entwurf verknüpfen will
- **THEN** bietet die App ihn nicht an, und das System lehnt eine direkte Anfrage ab

#### Scenario: Zusage im Chat

- **WHEN** Petra im Chat zusagt, den Einsatz zu übernehmen
- **THEN** bleibt der Einsatz bei Aylin, bis die Planung ihn ändert

### Requirement: Ungelesenes und Erwähnungen

Das System SHALL je Person und Raum den Lesestand führen. Ungelesene Räume MUST einen Punkt zeigen; Erwähnungen und Antworten auf eigene Nachrichten MUST als Zahl erscheinen. Die Zahl am Bereich „Chat“ MUST nur Erwähnungen und Antworten zählen, auch aus stummgeschalteten Räumen. Der Lesestand MUST auf allen Geräten einer Person gleich sein. Antworten haben einen eigenen Lesestand je Unterhaltung: Sie zählen, bis die Unterhaltung gelesen ist, auch wenn der Raum schon gelesen ist. Der Punkt eines Raums verschwindet, wenn der Raum gelesen ist und keine Erwähnung oder Antwort offen ist. Vermerke, eigene und gelöschte Nachrichten zählen nicht. Verlauf und Unterhaltung MUST der Person dazu nennen, mit welcher Nachricht ihr Ungelesenes beginnt, auch wenn diese älter ist als der geladene Ausschnitt. Der Lesestand MUST nur der Person selbst dienen und weder für andere sichtbar sein noch im Änderungsprotokoll, im Zugriffsprotokoll oder in Auswertungen erscheinen. Automatische Abfragen MUST nur dann ohne Eintrag im Zugriffsprotokoll bleiben, wenn sie Neues holen und die Person den Raum, bei Antworten die Unterhaltung, in den letzten 24 Stunden selbst mit einer protokollierten Abfrage geöffnet hat. Abfragen älterer Einträge oder vom Anfang an MUST protokolliert werden. Der Chat MUST NOT Hinweise an der Glocke erzeugen.

#### Scenario: Ungelesene Nachricht ohne Erwähnung
- **Story:** S23 AK2

- **WHEN** Thomas in „Allgemein“ schreibt, ohne Petra zu erwähnen
- **THEN** zeigt „Allgemein“ bei Petra einen Punkt, und die Zahl am Bereich „Chat“ bleibt unverändert

#### Scenario: Erwähnung
- **Story:** S23 AK2

- **WHEN** Fatima Petra in „Frühdienst“ erwähnt
- **THEN** zeigen der Raum und der Bereich „Chat“ bei Petra die Zahl 1, und die Glocke bleibt unverändert

#### Scenario: Auf einem anderen Gerät gelesen
- **Story:** S23 AK2

- **WHEN** Petra den Raum auf dem Telefon liest und danach die Web-App öffnet
- **THEN** ist der Raum dort gelesen

### Requirement: Chat ohne Verbindung

Die App SHALL ohne Verbindung den in der laufenden Sitzung geladenen Verlauf mit seinem Stand zeigen und neue Nachrichten vormerken. Den Verlauf MUST sie nur im Arbeitsspeicher halten und bei jedem Sitzungsende entfernen. Vorgemerkte Nachrichten MUST als wartend erkennbar sein, sich vor dem Senden löschen lassen und nach Rückkehr der Verbindung genau einmal in ihrer Reihenfolge gesendet werden. Vorgemerkte Nachrichten MUST eine Sperre wegen Inaktivität überstehen und nach der Anmeldung derselben Person gesendet werden. Vor einer Abmeldung von Hand MUST die App warnen, dass sie gelöscht werden. Eine nicht übertragbare Einsatzerfassung MUST NOT Nachrichten aufhalten und umgekehrt.

#### Scenario: Nachricht im Funkloch
- **Story:** S23 AK3

- **GIVEN** Petra hat keine Verbindung
- **WHEN** sie eine Nachricht schreibt und später wieder Verbindung hat
- **THEN** zeigt die App die Nachricht zuerst als wartend und sendet sie dann genau einmal

#### Scenario: Sperre wegen Inaktivität
- **Story:** S23 AK3

- **GIVEN** Petra hat eine wartende Nachricht
- **WHEN** die App sie wegen Inaktivität abmeldet und sie sich mit Verbindung wieder anmeldet
- **THEN** wird die Nachricht gesendet, und der Verlauf wird neu geladen

#### Scenario: Raum inzwischen archiviert
- **Story:** S23 AK3

- **WHEN** Petras wartende Nachricht einen inzwischen archivierten Raum erreicht
- **THEN** lehnt das System sie ab, und die App zeigt Petra Raum, Zeitpunkt und Grund

#### Scenario: Zugriff inzwischen entzogen
- **Story:** S23 AK3

- **GIVEN** Petra hat eine wartende Nachricht in „Frühdienst“
- **WHEN** sie vor dem Senden aus dem Raum entfernt wird
- **THEN** lehnt das System die Nachricht ab, und die App sagt Petra, dass sie nicht gesendet wurde

### Requirement: Nachrichten löschen

Das System SHALL das Löschen nur Zugängen mit der Berechtigung, Nachrichten zu löschen, in ihren Räumen erlauben, auch in archivierten. Davon ausgenommen ist das Löschen von Treffern der Datenschutzsuche nach „Aufbewahrung und Betroffenenrechte“. Admin, Geschäftsführung und Pflegedienstleitung MUST diese Berechtigung standardmäßig haben, Verwaltung, Teamleitung und Betreuungskraft nicht. Ohne sie MUST auch das Löschen eigener gesendeter Nachrichten abgelehnt werden. Beim Löschen MUST der Inhalt mit Text, Erwähnungen, Einsatzverweis und Reaktionen aus allen Anzeigen, Protokollen, gespeicherten Antworten und der Suche verschwinden; nur in verschlüsselten Sicherungen bleibt er bis zu deren Ablauf enthalten; sichtbar bleiben Verfasser:in, wer gelöscht hat und wann. Antworten auf eine gelöschte Nachricht MUST erhalten bleiben.

#### Scenario: Pflegedienstleitung löscht eine Nachricht

- **WHEN** Karin mit der Rolle Pflegedienstleitung eine Nachricht löscht
- **THEN** zeigt der Raum statt des Textes, dass Karin sie gelöscht hat und wann

#### Scenario: Eigene Nachricht ohne Berechtigung

- **WHEN** Petra ihre eigene gesendete Nachricht löschen will
- **THEN** bietet die App es nicht an, und das System lehnt eine direkte Anfrage ab

#### Scenario: Gelöschter Text im Änderungsprotokoll

- **WHEN** Admin nach dem Löschen das Änderungsprotokoll einsieht
- **THEN** steht dort die Löschung, aber nicht der Text der Nachricht

### Requirement: Räume im Änderungsprotokoll

Änderungsprotokoll, Verlauf, Versionen, Versionsvergleich und die zugehörigen Werkzeuge MUST Personen, die nicht Mitglied eines Raums sind, von ihm nur Name, Art und Archivstatus zeigen. Für sie MUST ein Eintrag zum Raum nur diese enthalten und MUST NOT Zweck, Rollen oder ausgewählte Personen; Einträge zu den ausgewählten Personen und Änderungen, die weder Name noch Art noch Archivstatus betreffen, MUST fehlen. Wer einen Raum angelegt und wer ihn übernommen hat, MAY für alle sichtbar bleiben, die das Änderungsprotokoll lesen dürfen. Von Nachrichten MUST für sie nur die Löschung erscheinen, mit Raum, löschender Person und Zeitpunkt, ohne Verfasser:in und Text; Anlegen und Ändern MUST fehlen. Mitglieder, die das Änderungsprotokoll lesen dürfen, SHALL die Einträge ihrer Räume sehen, ohne den Text der Nachrichten. Bei ausgeschaltetem Modul `chat` gilt dafür niemand als Mitglied. Wer einen Raum stummgeschaltet, gelesen oder geöffnet hat, MUST NOT dort erscheinen, auch nicht für Mitglieder.

Zugriffsprotokoll und das zugehörige Werkzeug MUST Personen, die nicht Mitglied eines Raums sind, weder die Kennung des Raums noch die seiner Nachrichten nennen, und eine Filterung nach einer solchen Kennung MUST NOT die Einträge des Chats finden. Bei ausgeschaltetem Modul `chat` gilt dafür niemand als Mitglied. Was die Aufbewahrungsfrist löscht, MUST für sie in Änderungs- und Zugriffsprotokoll fehlen.

#### Scenario: Zugriffsprotokoll ohne Mitgliedschaft

- **GIVEN** Petra hat in einem Raum geschrieben, in dem Admin nicht Mitglied ist
- **WHEN** Admin das Zugriffsprotokoll abruft
- **THEN** stehen dort Petras Anfragen ohne Raum und Nachricht

#### Scenario: Änderungsprotokoll ohne Mitgliedschaft

- **GIVEN** ein Raum mit ausgewählten Personen, in dem Admin nicht Mitglied ist
- **WHEN** Admin das Änderungsprotokoll, den Verlauf des Raums und dessen Versionen abruft
- **THEN** stehen dort Name, Art und Archivstatus, aber weder Zweck noch ausgewählte Personen noch wer dort wann geschrieben hat

### Requirement: Aufbewahrung und Betroffenenrechte

Das System MUST Nachrichten standardmäßig unbefristet aufbewahren. Zugänge, die Aufbewahrungsfristen des Mandanten ändern dürfen, SHALL stattdessen eine Frist einstellen können, nach der Nachrichten samt Antworten endgültig gelöscht werden. Die Frist zählt ab der jüngsten Nachricht einer Unterhaltung. Sie wird in ganzen Monaten von 1 bis 360 eingestellt. Vor dem Einstellen oder Verkürzen MUST die App bestätigen lassen, dass auch vorhandene Nachrichten unwiderruflich gelöscht werden. Gelöschte Nachrichten laufen wie andere ab; Vermerke über die Mitglieder eines Raums bleiben. Die Einstellung und der Lauf wirken auch bei ausgeschaltetem Modul `chat`. Zugänge mit der Berechtigung für Datenschutz SHALL Nachrichten in allen Räumen des Mandanten nach Text durchsuchen und Treffer löschen können, auch ohne Mitgliedschaft. Die Suche MUST mindestens drei Zeichen und die Angabe des Anlasses verlangen. Das Protokoll MUST Person, Zeitpunkt, Anlass und Trefferzahl nennen, aber nicht den Suchbegriff. Die Suche MUST den Text so durchsuchen, wie er angezeigt wird, also mit den Namen der Erwähnten, ohne Groß- und Kleinschreibung, verschiedene Schreibweisen von Umlauten und mehrfachen Leerraum zu unterscheiden, und die 200 neuesten Treffer mit der Gesamtzahl zeigen. Der Anlass MUST höchstens 200 Zeichen lang sein und darf weder den Suchbegriff noch eines seiner Wörter ab drei Zeichen enthalten, Anreden und Füllwörter ausgenommen, sonst stünde der Name im Protokoll. Auch das Löschen eines Treffers MUST einen Anlass verlangen und mit Person, Zeitpunkt und Anlass protokolliert werden. Suche, Löschen und Datenauskunft MUST auch bei ausgeschaltetem Modul `chat` möglich sein. Die Datenauskunft einer Mitarbeiterin MUST ihre eigenen Nachrichten enthalten, aber nicht die Nachrichten anderer; vor der Herausgabe MUST das System auf mögliche Angaben Dritter hinweisen. Zur Datenauskunft gehören auch ihre Reaktionen und die Vermerke, die sie nennen, nicht aber ihr Lesestand, der nur ihr selbst dient; gelöschte Nachrichten stehen dort ohne Text. Bei der Auskunft über eine Kundin MUST es die Suche im Chat anbieten. Wird eine Mitarbeiterin gelöscht, archiviert oder anonymisiert, MUST ihr Name an ihren Nachrichten und Erwähnungen durch ein Pseudonym ersetzt werden. Sie MUST dabei aus der Personenauswahl jedes Raums entfernt werden, mit Vermerk im Raum, und ihr Lesestand MUST gelöscht werden. Für Zugänge des Personals ohne Mitarbeiterdatensatz MUST dasselbe gelten. Dafür SHALL eine Person mit der Berechtigung für Datenschutz, die den Zugang auch entsperren darf, einen gesperrten Zugang ohne Mitarbeiterdatensatz anonymisieren können; sie bestätigt mit dem Namen des Zugangs. Dabei MUST auch die Gerätenamen und die Hinweise des Zugangs entfernt werden. Ein anonymisierter Zugang MUST gesperrt bleiben. Vor dem Löschen oder Archivieren einer Kundin oder eines Kunden MUST das System auf mögliche Nachrichten im Chat hinweisen und die Suche nach dem Namen anbieten.

#### Scenario: Keine Frist eingestellt

- **WHEN** ein Mandant keine Frist für Nachrichten eingestellt hat
- **THEN** löscht der Aufbewahrungslauf keine Nachrichten

#### Scenario: Frist eingestellt

- **GIVEN** eine Frist von 12 Monaten
- **WHEN** der Aufbewahrungslauf startet
- **THEN** sind Unterhaltungen, deren jüngste Nachricht älter als 12 Monate ist, endgültig gelöscht, und eine 13 Monate alte Nachricht mit einer Antwort von gestern bleibt

#### Scenario: Löschersuchen einer Kundin

- **WHEN** eine Berechtigte für Datenschutz vor dem Löschen von Frau Meier nach ihrem Namen sucht
- **THEN** findet sie Treffer auch in Räumen, in denen sie nicht Mitglied ist, kann sie löschen, und die Suche ist protokolliert

#### Scenario: Suche ohne Berechtigung

- **WHEN** Nicole ohne die Berechtigung für Datenschutz die Suche über alle Räume aufruft
- **THEN** verweigert das System den Zugriff

#### Scenario: Suchbegriff im Anlass

- **WHEN** die Berechtigte nach „Meier“ sucht und als Anlass „Frau Meier bittet um Löschung“ angibt
- **THEN** lehnt das System die Suche ab, und der Anlass wird nicht protokolliert

#### Scenario: Modul ausgeschaltet

- **GIVEN** der Mandant hat das Modul `chat` ausgeschaltet
- **WHEN** die Berechtigte für Datenschutz nach Nachrichten sucht
- **THEN** findet und löscht sie Treffer wie bei eingeschaltetem Modul

#### Scenario: Mitarbeiterin archiviert

- **WHEN** Petra archiviert wird
- **THEN** bleiben ihre Nachrichten mit einem Pseudonym statt ihres Namens erhalten

#### Scenario: Zugang ohne Mitarbeiterdatensatz

- **GIVEN** Aylins gesperrter Zugang ohne Mitarbeiterdatensatz
- **WHEN** die Berechtigte für Datenschutz ihn anonymisiert
- **THEN** bleiben Aylins Nachrichten unter einem Pseudonym erhalten

#### Scenario: Datenauskunft einer Mitarbeiterin

- **WHEN** das Büro die Datenauskunft für Petra abruft
- **THEN** enthält sie Petras Nachrichten mit Raum und Zeitpunkt, aber keine Nachrichten anderer
