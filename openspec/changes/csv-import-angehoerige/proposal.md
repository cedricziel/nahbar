# Proposal

## Why

Die Kundentabelle nennt je Kunde einen Angehörigen mit Beziehung, Telefon und E-Mail-Adresse. Der Kunden-Import ließ diese Spalten aus; das Büro hat die Kontakte danach von Hand angelegt. Für die Inbetriebnahme muss der Import sie übernehmen.

## What Changes

- Neue Importfelder „Kontakt (Name)“, „Kontakt (Beziehung)“, „Kontakt (Telefon)“ und „Kontakt (E-Mail)“ für Kunden. Aus ihnen entsteht genau ein Kontakt des Kunden, mit denselben Regeln wie bei der Eingabe von Hand.
- Ohne Namen entsteht kein Kontakt; stehen Beziehung, Telefon oder E-Mail-Adresse ohne Namen in der Zeile, meldet der Import die Zeile.
- Der Kontakt ist nicht bevollmächtigt (`authorized=false`); eine Vollmacht kann die Datei nicht belegen.
- Die Anschrift des Angehörigen bleibt unzugeordnet: Das Kontaktmodell hat dafür kein Feld, und die Erweiterung (Modell, Validierung, App, Feldansicht) ist nicht klein.
- Sichtbarkeit ändert sich nicht: Importierte Kontakte liegen wie manuell angelegte am Kunden und erscheinen nur dort, wo Kontakte heute erscheinen, in der Feldansicht nur bei eigenen Kunden (S15).

## Capabilities

### Modified Capabilities

- `csv-import`: Kunden-Import um Kontaktfelder.

## Impact

Go-API: `import_fields.go`, `import_plan.go`. Der Import-Assistent der App liest die Felder aus der Vorschau und braucht keine Änderung.
