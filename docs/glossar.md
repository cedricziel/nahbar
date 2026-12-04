# Glossar

Die Begriffe gelten für die Oberfläche, Fehlermeldungen der API, PDFs und die Dokumentation.

## Personal

| Kontext                                            | Begriff         | Beispiel                                   |
| -------------------------------------------------- | --------------- | ------------------------------------------ |
| Mehrzahl, Menüpunkte, Überschriften                | Mitarbeitende   | „Mitarbeitende“, „Mitarbeitende im Detail“ |
| Einzahl in Feldern, Filtern und Meldungen          | Mitarbeiter:in  | „Mitarbeiter:in“, „je Mitarbeiter:in“      |
| Einzahl, wenn es um die Betreuung beim Kunden geht | Betreuungskraft | „Vorname der Betreuungskraft“              |

Nicht verwenden: „Mitarbeiter“ als Sammelbegriff, „Mitarbeiterin/Mitarbeiter“.

## Fehlermeldungen

Die API sendet bei Fehlern `error` auf Englisch für Protokolle und Entwicklung. Jede Meldung, die Benutzer auslösen können, trägt zusätzlich `message` auf Deutsch; jede `409` trägt einen `reason`. Die App zeigt nur `message` oder einen eigenen deutschen Standardtext, nie `error`.
