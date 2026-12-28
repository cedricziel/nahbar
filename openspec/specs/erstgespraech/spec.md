# erstgespraech Specification

## Purpose

Matthias hält die Angaben aus dem Erstgespräch am Kunden fest, und Petra findet vor Ort, was sie für den Einsatz braucht.

## Requirements

### Requirement: Angaben aus dem Erstgespräch

Ein Kunde SHALL diese optionalen Angaben haben können: E-Mail für Rechnungen, Wegbeschreibung, ambulanter Dienst im Haus (ja, nein oder unbekannt, vorgegeben unbekannt) mit dem Namen des Dienstes, Hausarzt mit Name und Telefon, Aufgaben (Auswahl und Freitext), Absprachen, gesundheitliche Besonderheiten (Auswahl und Freitext), Herkunft („Woher kennen Sie uns?“, Auswahl und bei „Sonstiges“ Freitext) und Versicherungsart (gesetzlich oder privat). Zugänge, die Kunden bearbeiten dürfen, MUST die Angaben im Kundendialog erfassen und ändern können; die Kundenseite MUST sie in einer Karte „Erstgespräch“ zeigen. Der Name des ambulanten Dienstes MUST nur bei „ja“ möglich sein. Die E-Mail für Rechnungen MUST eine gültige E-Mail-Adresse sein. Jede Änderung SHALL im Änderungsverlauf des Kunden stehen. Kundenzugänge MUST keine dieser Angaben erhalten.

#### Scenario: Erstgespräch erfassen

- **WHEN** Matthias bei Frau Meier „Ambulanter Dienst im Haus: ja, Pflegedienst Sonnenschein“, die Aufgaben „Saugen“ und „Bad“ mit „Blumen gießen“, die Besonderheit „insulinpflichtig / Unterzuckerung möglich“ und die Herkunft „Pflegeberatung“ speichert
- **THEN** zeigt die Karte „Erstgespräch“ auf ihrer Kundenseite genau diese Angaben

#### Scenario: Ambulanter Dienst ohne Namen

- **WHEN** Matthias „Ambulanter Dienst im Haus: nein“ wählt und trotzdem einen Namen sendet
- **THEN** lehnt Nahbar die Eingabe mit `422` am Feld „Name des Dienstes“ ab, und der Dialog bietet das Namensfeld bei „nein“ gar nicht an

#### Scenario: Ungültige Rechnungs-E-Mail

- **WHEN** Matthias als E-Mail für Rechnungen „rechnung-at-beispiel.de“ speichert
- **THEN** lehnt Nahbar die Eingabe mit `422` und einer deutschen Meldung am Feld „E-Mail für Rechnungen“ ab

#### Scenario: Erstgespräch auf der Kundenseite

- **WHEN** Nicole die Kundenseite eines Kunden öffnet, für den keine Angaben aus dem Erstgespräch erfasst sind
- **THEN** zeigt die Karte „Erstgespräch“ „Noch nichts erfasst“ und einen Knopf zum Bearbeiten

#### Scenario: Änderungsverlauf

- **WHEN** Matthias die Absprachen von Frau Meier von „Schlüssel beim Nachbarn“ auf „Schlüsselkasten am Eingang“ ändert
- **THEN** nennt der Änderungsverlauf von Frau Meier Matthias, den alten und den neuen Wert

#### Scenario: Kundin sieht das Erstgespräch nicht

- **WHEN** Frau Meier (kunde@) ihre Daten abruft
- **THEN** enthält die Antwort keine Angabe aus dem Erstgespräch

### Requirement: Auswahllisten des Mandanten

Der Mandant SHALL je eine Liste für Aufgaben, gesundheitliche Besonderheiten und Herkunft führen, gepflegt von Zugängen mit dem Recht, Kataloge zu bearbeiten. Ein neuer Mandant MUST Vorgaben erhalten: Aufgaben „Saugen“, „Wischen“, „Bad“, „Fenster“, „Küche“; Besonderheiten „insulinpflichtig / Unterzuckerung möglich“, „immobil“, „dement“; Herkunft unter anderem „Pflegekasse“, „Pflegeberatung“ und „Sonstiges“. Einträge MUST sich hinzufügen, umbenennen, sortieren und deaktivieren lassen; ein Eintrag MUST je Liste eindeutig sein, ohne Rücksicht auf Groß- und Kleinschreibung. Bei einem Kunden gespeicherte Auswahlen MUST unverändert bleiben, wenn ein Eintrag später umbenannt oder deaktiviert wird.

#### Scenario: Vorgaben für neue Mandanten

- **WHEN** ein neuer Mandant eingerichtet wird und Matthias zum ersten Mal einen Kunden anlegt
- **THEN** bietet der Dialog die Aufgaben „Saugen“, „Wischen“, „Bad“, „Fenster“ und „Küche“ und die Besonderheiten „insulinpflichtig / Unterzuckerung möglich“, „immobil“ und „dement“ an

#### Scenario: Aufgabenliste erweitern

- **WHEN** Matthias in den Einstellungen die Aufgabe „Einkaufen“ hinzufügt
- **THEN** bietet der Kundendialog „Einkaufen“ zur Auswahl an, und ein zweites „einkaufen“ lehnt Nahbar mit einer deutschen Meldung ab

#### Scenario: Eintrag deaktivieren

- **WHEN** Matthias die Aufgabe „Fenster“ deaktiviert, die bei Frau Meier gewählt ist
- **THEN** bietet der Kundendialog „Fenster“ nicht mehr an, und bei Frau Meier steht „Fenster“ weiter unter den Aufgaben

### Requirement: Erstgespräch in der Feld-App

Die Feld-App SHALL Petra bei jedem eigenen veröffentlichten Einsatz die Wegbeschreibung, die Aufgaben samt Freitext, die Absprachen und die gesundheitlichen Besonderheiten des Kunden zeigen, bevor sie den Einsatz startet, zusammen mit den Kundenhinweisen. Hausarzt, ambulanter Dienst, Herkunft, Versicherungsart und Rechnungs-E-Mail MUST NOT an die Feld-App gehen. Feldkräfte ohne eigenen veröffentlichten Einsatz bei diesem Kunden MUST keine dieser Angaben erhalten.

#### Scenario: Petra sieht das Erstgespräch im Einsatz

- **GIVEN** bei Frau Meier sind die Wegbeschreibung „Hinterhaus, zweite Klingel von oben“, die Aufgaben „Saugen“ und „Bad“ und die Besonderheit „insulinpflichtig / Unterzuckerung möglich“ erfasst
- **WHEN** Petra ihren veröffentlichten Einsatz bei Frau Meier im Tagesplan öffnet
- **THEN** zeigt die App Wegbeschreibung, Aufgaben und Besonderheit oberhalb der Schaltfläche „Einsatz starten“, aber weder Hausarzt noch Herkunft

#### Scenario: Kein Erstgespräch für Fremde

- **WHEN** Petra den Einsatz einer Kollegin bei einem anderen Kunden abruft
- **THEN** antwortet die API mit `403 Forbidden` ohne Angaben aus dem Erstgespräch

### Requirement: Erstgespräch im Datenschutz

Gesundheitliche Besonderheiten und Hausarzt SHALL als Gesundheitsdaten gelten. Die Datenauskunft eines Kunden MUST alle Angaben aus dem Erstgespräch enthalten, und Löschung oder Anonymisierung des Kunden MUST sie leeren.

#### Scenario: Löschung leert das Erstgespräch

- **WHEN** das Büro einen Kunden mit erfasstem Erstgespräch nach Ablauf der Aufbewahrung anonymisiert
- **THEN** sind Wegbeschreibung, Aufgaben, Absprachen, Besonderheiten, Hausarzt, Herkunft und Rechnungs-E-Mail leer, und die Auswahllisten des Mandanten bleiben unverändert

### Requirement: Patientenverfügung im Erstgespräch

Das Erstgespräch SHALL „Patientenverfügung vorhanden“ (ja, nein oder unbekannt) und bei „ja“ ein optionales Feld „Wo liegt sie?“ haben. Das Dokument MUST NOT in Nahbar gespeichert werden. Die Angaben MUST wie die gesundheitlichen Besonderheiten geschützt, in der Datenauskunft enthalten und beim Löschen geleert werden.

#### Scenario: Ablageort erfassen

- **WHEN** Nicole bei Frau Meier „ja“ und „beim Sohn“ speichert
- **THEN** zeigt die Karte „Erstgespräch“ „Patientenverfügung: ja, beim Sohn“
