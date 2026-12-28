# mitarbeiter-dokumente Specification

## Purpose

Matthias legt die Unterlagen einer Kraft in Nahbar ab, und Nahbar erinnert ihn rechtzeitig, wenn ein Nachweis neu geprüft werden muss oder fehlt.

## Requirements

### Requirement: Dokumente einer Kraft

Die Mitarbeiterseite SHALL einen Abschnitt „Dokumente“ haben. Ein Dokument MUST eine Art aus dieser Liste haben: Führerschein, Führungszeugnis, Erste Hilfe, Infektionsschutzbelehrung, Krankenversicherungskarte, Personalausweis, Berufsurkunde oder Fortbildungsnachweis, Schwerbehindertennachweis, Befreiung von der Rentenversicherung, Geburtsurkunde eines Kindes, Sonstiges. Jedes Dokument MUST ein Ausstellungs- oder Prüfdatum haben und darf ein „gültig bis“ und eine Notiz haben. Dateien MUST PDF, JPEG oder PNG sein. Die Art „Berufsurkunde oder Fortbildungsnachweis“ SHALL die App nur anbieten, wenn die Kraft die Basisqualifikation hat.

#### Scenario: Führerschein ablegen

- **WHEN** Matthias für Petra einen Führerschein als PDF mit Prüfdatum 1. März 2026 hochlädt
- **THEN** zeigt Petras Mitarbeiterseite unter „Dokumente“ den Führerschein mit Prüfdatum und Wiedervorlage 1. März 2028

#### Scenario: Falscher Dateityp

- **WHEN** Matthias für Petra eine Word-Datei als Erste-Hilfe-Nachweis hochlädt
- **THEN** lehnt Nahbar mit dem Hinweis ab, dass nur PDF, JPEG oder PNG erlaubt sind, und legt nichts an

#### Scenario: Berufsurkunde nur mit Basisqualifikation

- **WHEN** Matthias bei einer Kraft ohne Basisqualifikation ein Dokument hinzufügt
- **THEN** bietet die Auswahl der Art „Berufsurkunde oder Fortbildungsnachweis“ nicht an, bei Petra mit Basisqualifikation schon

#### Scenario: Neuer Nachweis ersetzt den alten

- **WHEN** Matthias für Petra einen zweiten Führerschein mit Prüfdatum 1. Februar 2028 hochlädt
- **THEN** richtet sich die Wiedervorlage nach dem neuen Dokument (1. Februar 2030), und das alte steht darunter im Verlauf

### Requirement: Führungszeugnis nur eingesehen

Für ein Führungszeugnis SHALL das Büro statt einer Datei „nur eingesehen“ mit dem Datum der Einsicht vermerken können. Die App MUST „nur eingesehen“ vorschlagen. Für alle anderen Arten MUST eine Datei Pflicht sein.

#### Scenario: Einsicht vermerken

- **WHEN** Matthias bei Petra ein Führungszeugnis als „nur eingesehen am 10. Januar 2026“ vermerkt
- **THEN** zeigt die Mitarbeiterseite „Führungszeugnis eingesehen am 10.01.2026, Wiedervorlage 10.01.2028“ ohne Datei

#### Scenario: Ohne Datei bei anderer Art

- **WHEN** Matthias einen Erste-Hilfe-Nachweis ohne Datei speichern will
- **THEN** lehnt Nahbar mit einem Feldfehler an der Datei ab

### Requirement: Prüfabstand je Dokumentart

Jeder Mandant SHALL je Dokumentart einen Prüfabstand in Monaten (1 bis 120) oder keinen festlegen können. Ohne eigene Einstellung MUST für Führerschein, Führungszeugnis, Erste Hilfe und Infektionsschutz je 24 Monate gelten, für alle anderen Arten keiner. Die Wiedervorlage eines Dokuments MUST sein „gültig bis“ sein, wenn eingetragen, sonst das Prüfdatum plus Prüfabstand, sonst keine. Ein geänderter Prüfabstand MUST sofort für alle Dokumente ohne „gültig bis“ gelten.

#### Scenario: Führerschein alle 18 Monate

- **WHEN** Matthias den Prüfabstand für Führerscheine auf 18 Monate stellt
- **THEN** wird die Wiedervorlage von Petras Führerschein mit Prüfdatum 1. März 2026 der 1. September 2027

#### Scenario: Infektionsschutz nach zwei Jahren

- **WHEN** Matthias keinen eigenen Abstand gesetzt hat und Petras Belehrung zum Infektionsschutz am 1. März 2026 geprüft wurde
- **THEN** ist die Wiedervorlage der 1. März 2028

#### Scenario: Personalausweis mit Ablaufdatum

- **WHEN** Matthias für Petra einen Personalausweis mit „gültig bis 30. Juni 2027“ hochlädt
- **THEN** ist die Wiedervorlage der 30. Juni 2027, obwohl Personalausweise keinen Prüfabstand haben

#### Scenario: Unzulässiger Prüfabstand

- **WHEN** Matthias den Prüfabstand für Erste Hilfe auf 0 Monate stellt
- **THEN** lehnt Nahbar mit einem Feldfehler ab und behält den bisherigen Abstand

### Requirement: Warnung vor der Wiedervorlage

Die Mitarbeiterliste und die Mitarbeiterseite MUST eine Kraft mit Warnung zeigen, wenn eine Wiedervorlage in 60 Tagen oder weniger fällig oder bereits überschritten ist, in derselben Darstellung wie ablaufende Qualifikationen. Die Warnung MUST Art und Datum nennen, etwa „Führerschein: Wiedervorlage 01.03.2028“, und überschrittene Termine als „überfällig“ kennzeichnen. Die Mitarbeiterliste MUST sich auf Kräfte mit fälliger Wiedervorlage filtern lassen. Ausgeschiedene Kräfte MUST keine Warnung erhalten.

#### Scenario: Wiedervorlage in 45 Tagen

- **WHEN** Petras Führungszeugnis in 45 Tagen zur Wiedervorlage fällig ist und Matthias die Mitarbeiterliste öffnet
- **THEN** trägt Petra die Warnung „Führungszeugnis: Wiedervorlage“ mit Datum, und der Filter „Wiedervorlage fällig“ zeigt sie

#### Scenario: Überfällige Wiedervorlage

- **WHEN** Petras Erste-Hilfe-Nachweis seit zehn Tagen zur Wiedervorlage fällig ist
- **THEN** zeigt die Mitarbeiterliste die Warnung als „überfällig“

#### Scenario: Ausgeschiedene Kraft

- **WHEN** eine Kraft mit überfälligem Führerschein am Vortag ausgeschieden ist
- **THEN** trägt sie in der Mitarbeiterliste keine Warnung

### Requirement: Hinweis auf fehlende Nachweise

Nahbar MUST bei einer Kraft „Nachweis fehlt“ mit der Art anzeigen, wenn sie Schwerbehinderung „ja“ ohne Schwerbehindertennachweis, die Basisqualifikation ohne Berufsurkunde oder Fortbildungsnachweis oder bei Minijob die Befreiung von der Rentenversicherung „ja“ ohne Nachweis hat. Der Hinweis MUST in der Mitarbeiterliste und auf der Mitarbeiterseite stehen und verschwinden, sobald ein passendes Dokument vorliegt.

#### Scenario: Schwerbehinderung ohne Nachweis

- **WHEN** Matthias bei Petra „Schwerbehinderung: ja“ speichert, ohne einen Nachweis hochzuladen
- **THEN** zeigt Petras Mitarbeiterseite „Nachweis fehlt: Schwerbehindertennachweis“, und nach dem Hochladen ist der Hinweis weg

#### Scenario: Basisqualifikation ohne Urkunde

- **WHEN** Matthias bei Petra die Basisqualifikation ankreuzt und keine Berufsurkunde und keinen Fortbildungsnachweis hat
- **THEN** zeigt die Mitarbeiterliste bei Petra „Nachweis fehlt: Berufsurkunde oder Fortbildungsnachweis“

### Requirement: Schutz der Mitarbeiterdokumente

Dokumente und Dateien MUST nur Zugänge mit `personalakte.lesen` sehen und herunterladen, nur Zugänge mit `personalakte.bearbeiten` hochladen, ändern und löschen. Zugänge mit nur `mitarbeitende.lesen` MUST Warnungen und Hinweise mit Art und Datum sehen, aber keine Datei und keine Notiz. Prüfabstände MUST nur Zugänge ändern, die die Betriebsdaten pflegen dürfen. Jeder Abruf einer Datei MUST im Zugriffsprotokoll stehen. Dokumente MUST zur Datenauskunft und zur Löschung der Kraft gehören. Assistent und MCP-Werkzeuge MUST nur Art und Wiedervorlage ausgeben.

#### Scenario: Teamleitung sieht die Warnung, nicht die Datei

- **WHEN** eine Teamleitung ohne `personalakte.lesen` Petras Mitarbeiterseite öffnet und Petras Führerschein abrufen will
- **THEN** sieht sie die Warnung „Führerschein: Wiedervorlage“, und der Abruf der Datei antwortet mit `403`

#### Scenario: Abruf im Zugriffsprotokoll

- **WHEN** Matthias Petras Führungszeugnis-Datei herunterlädt
- **THEN** steht der Abruf mit Matthias' Zugang, der Route und den IDs von Petra und dem Dokument im Zugriffsprotokoll

#### Scenario: Dokument löschen

- **WHEN** Matthias einen veralteten Personalausweis von Petra löscht
- **THEN** ist die Datei weg, der Änderungsverlauf nennt die Löschung, und die Wiedervorlage richtet sich nach dem verbleibenden Dokument
