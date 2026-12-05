# Proposal

## Why

Die Kopfzeilen-Suche aus `bedienbare-oberflaeche` findet nur Teilstrings in drei Listen, öffnet sich nur per Klick und kennt weder Seiten noch Aktionen. Wer Bürokraft ist, wechselt täglich zwischen Kunden, Rechnungen und Dienstplan und klickt dafür durch die Navigation. Eine Befehlspalette bringt jede Seite, jede Person und jede häufige Aktion in zwei Tastendrücken und wenigen Buchstaben in Reichweite.

## What Changes

- Eine Suchmaschine in reinem Dart: unscharfe Treffer mit Rangfolge (exakt vor Wortanfang vor Teilstring vor Buchstabenfolge), deutscher Normalisierung (Umlaute, ß, Groß- und Kleinschreibung, Akzente), mehreren Suchbegriffen („berger köln“), Trefferpositionen zum Hervorheben und stabiler Reihenfolge bei Gleichstand. Der Index wird bei Datenänderungen neu gebaut, nicht bei jedem Tastendruck.
- Eine Palette als Überlagerung, geöffnet mit ⌘K (macOS), Strg+K oder „/“ außerhalb von Textfeldern, auf jeder Seite des Büro-Bereichs einschließlich der Detailseiten. Das Suchfeld der Kopfzeile öffnet dieselbe Palette; auf kleinen Bildschirmen steht dort ein Such-Symbol. Treffer sind nach Bereichen gruppiert, mit hervorgehobenen Treffern, einer Detailzeile, Tastaturbedienung und Screenreader-Beschriftung.
- Befehle: Seiten, die die Rolle öffnen darf, und Aktionen („Neuer Kunde“, „Neue Rechnung“, „Einsatz planen“, „Urlaub eintragen“, „Passwort ändern“, „Abmelden“), die vorhandene Dialoge und Routen nutzen. Präfixe: „>“ nur Befehle, „@“ Personen, „#“ Rechnungsnummern.
- Kontextaktionen zu einem Treffer (Kunde: öffnen, Einsatz planen, Rechnungen; Mitarbeitende: öffnen, Einsatz zuweisen, Urlaub eintragen) und zuletzt geöffnete Einträge bei leerer Eingabe, je Nutzer:in lokal gespeichert und bei der Abmeldung gelöscht.
- Intelligente Anfragen: deutsche Datumsangaben („heute“, „morgen“, „12.12.“) öffnen den Dienstplan dieses Tages, Statuswörter („offen“, „überfällig“) die gefilterte Rechnungsliste.

Nicht-Ziele: serverseitige Volltextsuche, die Oberflächen für Betreuungskräfte und Kundenportal, Suche in Dokumenten und Anhängen, frei konfigurierbare Tastenkürzel, ein neuer API-Endpunkt.

## Capabilities

### New Capabilities

- `befehlspalette`: Suche, Befehle, Kontextaktionen und zuletzt Geöffnetes in einer Palette.

### Modified Capabilities

Keine. Die Kopfzeilen-Suche aus `bedienbare-oberflaeche` geht in dieser Fähigkeit auf.

## Impact

- **Frontend:** neues Verzeichnis `lib/palette/` für Suchmaschine, Befehle und Oberfläche; `screens/global_search.dart` und `screens/shell.dart` öffnen die Palette; ein Tastenkürzel-Rahmen um die Seiten in `main.dart`.
- **Backend:** keine Änderung. Alle Daten stammen aus den bereits geladenen Listen des Mandanten.
- **Datenschutz:** Zuletzt Geöffnetes liegt nur auf dem Gerät, enthält Kennungen und Titel, aber keine weiteren Personendaten, und wird bei der Abmeldung gelöscht.
- **Deployment:** keine Änderung am Hive-Compose-Stack, keine Migration; die App wird nach jeder Ebene des Stapels wie üblich ausgeliefert.
