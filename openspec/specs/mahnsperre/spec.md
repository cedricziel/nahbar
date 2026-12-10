# mahnsperre Specification

## Purpose

Matthias nimmt eine Rechnung, die er klärt, von der Mahnung aus, ohne sie aus den Augen zu verlieren.

## Requirements

### Requirement: Mahnsperre setzen und aufheben

Zugänge mit `mahnungen.erstellen` SHALL für eine ausgestellte, nicht stornierte Rechnung eine Mahnsperre mit Grund und optionalem Enddatum setzen und wieder aufheben können. Der Grund MUST angegeben sein; das Enddatum MUST heute oder später liegen. Eine Sperre MUST ab dem Tag nach ihrem Enddatum von selbst nicht mehr gelten. Setzen und Aufheben SHALL im Änderungsverlauf der Rechnung stehen.

#### Scenario: Rechnung in Klärung mit der Pflegekasse

- **WHEN** Matthias für eine überfällige Rechnung von Frau Meier eine Mahnsperre mit Grund „Klärung mit der Pflegekasse“ bis 31. Januar 2027 setzt
- **THEN** zeigt die Rechnungsansicht „Mahnsperre bis 31.01.2027: Klärung mit der Pflegekasse“

#### Scenario: Sperre ohne Grund

- **WHEN** Matthias eine Mahnsperre ohne Grund setzen will
- **THEN** lehnt Nahbar mit einem Feldfehler am Grund ab und setzt keine Sperre

#### Scenario: Sperre läuft ab

- **WHEN** die Mahnsperre einer Rechnung bis 31. Januar 2027 gilt und Matthias die Mahnliste am 1. Februar 2027 öffnet
- **THEN** ist die Rechnung nicht mehr gesperrt und lässt sich mahnen

### Requirement: Gesperrte Rechnungen nicht mahnen

Eine gesperrte Rechnung MUST in der Mahnliste bleiben, solange sie überfällig ist, und das Kennzeichen „Mahnsperre“ mit Enddatum tragen. Die Mahnliste MUST sich nach „gesperrt“ und „nicht gesperrt“ filtern lassen. Eine Mahnung einer gesperrten Rechnung MUST mit `409` und dem Hinweis „Für diese Rechnung besteht eine Mahnsperre“ abgelehnt werden, auch über den Assistenten und MCP-Werkzeuge. Der Grund MUST weder im Mahnschreiben noch im Assistenten erscheinen.

#### Scenario: Mahnung trotz Sperre

- **WHEN** Matthias eine gesperrte Rechnung von Frau Meier mahnen will
- **THEN** antwortet die API mit `409` und „Für diese Rechnung besteht eine Mahnsperre bis 31.01.2027“, und es entsteht keine Mahnstufe und keine Gebühr

#### Scenario: Mahnliste ohne gesperrte Rechnungen

- **WHEN** Matthias in der Mahnliste den Filter „nicht gesperrt“ wählt
- **THEN** fehlt die gesperrte Rechnung von Frau Meier, und mit „alle“ steht sie mit dem Kennzeichen „Mahnsperre“ wieder da

#### Scenario: Assistent nennt keinen Grund

- **WHEN** Matthias den Assistenten nach überfälligen Rechnungen fragt
- **THEN** nennt die Antwort die Rechnung von Frau Meier als gesperrt, aber nicht den Grund
