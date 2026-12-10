## MODIFIED Requirements

### Requirement: Vollzeit-Wochenstunden des Betriebs

Jeder Mandant SHALL in den Betriebsdaten die Vollzeit-Wochenstunden einstellen können, vorgegeben 39,5, zulässig von 10 bis 48 Stunden mit höchstens zwei Nachkommastellen. Nur Zugänge mit dem Recht, die Betriebsdaten zu pflegen, MUST sie ändern dürfen. Die Einstellung MUST die Ableitung von Voll- und Teilzeit und die Umrechnung von Prozent in Stunden bestimmen. Bestehende Kräfte MUST beim nächsten Speichern neu eingestuft werden, nicht beim Ändern der Einstellung.

#### Scenario: Vollzeit ab 39,5 Stunden

- **WHEN** Matthias in einem neuen Mandanten ohne eigene Einstellung eine Kraft ohne Kästchen mit 39,5 Wochenstunden und eine zweite mit 39 Wochenstunden speichert
- **THEN** führt Nahbar die erste als Vollzeit und die zweite als Teilzeit, und die Betriebsdaten zeigen „Vollzeit: 39,5 Wochenstunden“

#### Scenario: Vollzeit auf 39 Stunden stellen

- **WHEN** Matthias die Vollzeit-Wochenstunden auf 39 stellt und danach eine Kraft ohne Kästchen mit 39 Wochenstunden speichert
- **THEN** führt Nahbar sie als Vollzeit

#### Scenario: Unzulässige Vollzeit

- **WHEN** Matthias die Vollzeit-Wochenstunden auf 60 stellt
- **THEN** lehnt Nahbar mit dem Hinweis „Vollzeit liegt zwischen 10 und 48 Wochenstunden“ ab und behält den bisherigen Wert

## ADDED Requirements

### Requirement: Umstellung der früheren Vorgabe

Ein Mandant, der beim Einspielen dieser Änderung noch auf der früheren Vorgabe von 40 Vollzeit-Wochenstunden steht, MUST einmalig auf 39,5 umgestellt werden. Dabei MUST jede seiner Kräfte ohne Ehrenamt und Minijob mit mindestens 39,5 Wochenstunden Vollzeit werden. Ein anderer Wert MUST unverändert bleiben.

#### Scenario: Frühere Vorgabe 40 wird 39,5

- **WHEN** die Änderung in einem Mandanten mit Vollzeit-Wochenstunden 40 eingespielt wird, in dem Sandra mit 39,5 und Melanie mit 26 Wochenstunden als Teilzeit geführt werden, und in einem zweiten Mandanten mit 38 Stunden
- **THEN** steht der erste Mandant auf 39,5, Sandra ist Vollzeit, Melanie bleibt Teilzeit, und der zweite Mandant bleibt bei 38
