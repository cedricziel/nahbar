# Proposal

## Why

Fährt Petra mit Frau Meier einkaufen, legt sie im eigenen Auto Kilometer zurück, die Nahbar nicht kennt: Die Fahrten entstehen nur aus Check-in und Check-out. Matthias hat am 28. Dezember 2026 entschieden: Die Kraft bekommt diese Kilometer erstattet, der Kunde zahlt sie nicht.

## What Changes

- Die Kraft trägt am Einsatz die Kilometer einer Einkaufsfahrt ein.
- Die Fahrt läuft mit Kilometersatz, Genehmigung und Unterschrift in ihrer Fahrtkostenabrechnung mit.
- Nachgereichte Fahrten eines abgeschlossenen Monats kommen in eine Nachtragsabrechnung.
- Das Büro korrigiert Kilometer oder verwirft eine falsch erfasste Einkaufsfahrt mit Begründung.
- Leistungsnachweis und Rechnungen bleiben unverändert.

Nicht-Ziele:

- Standort während der Fahrt aufzeichnen.
- Dienstwagen reservieren.

## Entscheidungen

1. Fahrten mit dem Dienstwagen werden dokumentiert, aber nicht erstattet (0,00 €). Bestätigt am 28. Dezember 2026.
2. Trifft eine Fahrt ein, wenn die Abrechnung des Monats schon eingereicht, genehmigt oder unterschrieben ist, bleibt diese Abrechnung unverändert. Das Büro erstellt für die nachgereichten Fahrten eine Nachtragsabrechnung. Entschieden am 28. Dezember 2026.

## Capabilities

### New Capabilities

- `einkaufsfahrten`: Kilometer mit dem Kunden erfassen und der Kraft erstatten.

## Impact

- **Backend:** Fahrt vom Typ Einkauf am Einsatz, Fahrtkostenabrechnung, Export.
- **Frontend:** Eingabe in der Feld-App, Anzeige auf der Fahrtkostenseite.
- **Deployment:** Migration, keine Änderung am Hive-Compose-Stack.
