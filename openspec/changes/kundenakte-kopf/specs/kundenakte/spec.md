## ADDED Requirements

### Requirement: Kundenkopf

Die Kundenseite SHALL über den Reitern einen farbig abgesetzten Kundenkopf zeigen: Foto, Name, Geburtsdatum mit Alter, Anschrift, Telefon, Pflegegrad, Kostenträger und den Status im Seniorenservice. Kopf und Reiter MUST sichtbar bleiben, während der Inhalt eines Reiters geblättert wird. In kleinen Fenstern SHALL der Kopf auf Foto, Name, Alter, Pflegegrad und Status schrumpfen.

#### Scenario: Kundenkopf auf dem PC

- **WHEN** das Büro einen Kunden am PC öffnet
- **THEN** stehen Name, Geburtsdatum mit Alter, Anschrift, Telefon, Pflegegrad, Kostenträger und der Status im Seniorenservice im Kopf über den Reitern

#### Scenario: Kopf und Reiter bleiben beim Blättern stehen

- **WHEN** das Büro in der Übersicht nach unten blättert
- **THEN** bleiben Kundenkopf und Reiter an ihrer Stelle

#### Scenario: Kompakter Kundenkopf

- **WHEN** das Fenster schmal oder niedrig ist
- **THEN** zeigt der Kopf Name, Alter, Pflegegrad und Status, und Anschrift, Telefon, Geburtsdatum und Kostenträger stehen zuoberst in der Übersicht

### Requirement: Reiterleiste füllt die Breite

Die Reiter der Kundenseite SHALL sich die Breite gleichmäßig teilen, solange sie lesbar bleiben, und der offene Reiter SHALL farbig hervorgehoben sein.

#### Scenario: Gleich breite Reiter

- **WHEN** das Büro einen Kunden am PC öffnet
- **THEN** sind alle Reiter gleich breit und füllen die Seite

### Requirement: Übersicht als Kacheln

Die Übersicht SHALL die Kacheln Bereiche, Budget, Fristen und Einsätze zeigen, am PC in zwei Spalten, sonst untereinander. Die Budgetkachel SHALL je Topf den Rest mit einer Ampel in Farbe und Worten nennen und die Prognose, wenn die Rolle sie sehen darf. Ein Topf gilt ab 80 % Verbrauch als fast ausgeschöpft und ab 100 % als überschritten.

#### Scenario: Kacheln der Übersicht

- **WHEN** das Büro einen Kunden am PC öffnet
- **THEN** stehen Bereiche und Budget nebeneinander, darunter Fristen und Einsätze

#### Scenario: Budget mit Ampel und Prognose

- **WHEN** ein Kunde 85 % der Verhinderungspflege verbraucht hat und der Entlastungsbetrag laut Planung im Oktober aufgebraucht ist
- **THEN** nennt die Kachel den Rest beider Töpfe, die Verhinderungspflege als fast ausgeschöpft und den Tag, bis zu dem der Entlastungsbetrag reicht

#### Scenario: Fristen aus der Akte

- **WHEN** ein Kunde ein Ende der Abtretungserklärung, ein Vertragsende oder verfallendes Budget hat
- **THEN** nennt die Kachel Fristen jedes Datum in zeitlicher Folge, hebt Fristen der nächsten 30 Tage und abgelaufene hervor und stellt eine fehlende Abtretungserklärung voran

### Requirement: Leistungen bei den Stammdaten

Der Einsatzbedarf SHALL im Reiter Stammdaten gepflegt werden. Die Übersicht SHALL ihn nur anzeigen.

#### Scenario: Einsatzbedarf bei den Stammdaten

- **WHEN** eine Person mit Planungsrecht den Reiter Stammdaten öffnet
- **THEN** kann sie den Einsatzbedarf dort bearbeiten, und die Übersicht zeigt ihn ohne Bearbeiten
