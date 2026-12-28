# Design

## Status eines Antrags

```
gestellt ──▶ in Prüfung ──▶ bewilligt
    │             └───────▶ abgelehnt
    ├──▶ bewilligt / abgelehnt
    └──▶ zurückgezogen (auch aus „in Prüfung“)
```

Bewilligt, abgelehnt und zurückgezogen schließen den Antrag. Ein Widerspruch ist ein neuer Antrag der Art „Widerspruch“. So bleibt der erste Bescheid unverändert.

## Berechtigungen

| Berechtigung | buero, geschaeftsfuehrung, verwaltung | pdl | teamleitung | betreuungskraft, kunde |
| --- | --- | --- | --- | --- |
| `antraege.lesen` | ja | ja | nein | nein |
| `antraege.bearbeiten` | ja | ja | nein | nein |

Die Teamleitung sieht heute auch keine Kundendokumente; Anträge folgen dem. Beide Berechtigungen gehören zum Modul `kundendokumente`. Eigene Rollen können sie frei vergeben. Sie gelten für die Kunden, die der Zugang sehen darf.

Das Änderungsprotokoll ist ein zweiter Weg zu denselben Inhalten. Deshalb gilt dort zusätzlich zu `aenderungen.lesen` das Leserecht des jeweiligen Inhalts samt Reichweite der Kunden, in der App, der API und den Werkzeugen des Assistenten. So behandelt Nahbar heute schon Vergütung und Personalakte.

## Datenschutz und Aufbewahrung

- Anträge und Bescheide enthalten Gesundheits- und Sozialdaten. Der Hinweis auf eine Wiedervorlage nennt nur Kunde und Art des Antrags.
- Geschlossene Anträge folgen der Frist „Schriftverkehr“ (Standard 6 Jahre) ab dem Ende des Kalenderjahres, in dem sie geschlossen wurden oder der bewilligte Zeitraum endete; das spätere Datum zählt.
- Ein angehängter Bescheid ist ein Kundendokument und behält dessen Fristen.

## Deployment

Kein neuer Dienst und keine neue Umgebungsvariable im Hive-Compose-Stack. Die Migration läuft wie bisher beim Start der neuen Version.
