# Teamübergreifende Einsicht für die Leitungsebene

## Warum

Matthias gliedert seinen Betrieb in drei Ebenen: 1. Geschäftsführung, 2. PDL und Teamleitung, 3. ausführende Mitarbeitende. Er will, dass die zweite Ebene über Teamgrenzen hinweg sieht, was jede Teamleitung in ihrem Team sieht: „auf Teamleiterebene sollen sie die gleichen Einsichten nehmen können wie der jeweilige Teamleiter (ausgenommen später die Pflegedokumentation in der Tagespflege)“.

Heute sieht eine Teamleitung Mitarbeitende und Kunden schon in allen Teams, Dienstplan, Einsätze, Abwesenheiten, Übersicht und Auslastung aber nur im eigenen Team. Springt Nicole für ein anderes Team ein oder stimmt sie sich mit einer anderen Teamleitung ab, fehlt ihr der Überblick.

## Was sich ändert

- **Lesen über alle Teams:** Die Systemrolle `teamleitung` sieht Dienstplan, Serien, Einsätze, Abwesenheiten und den Urlaubskalender, die Übersicht (Dashboard) und die Auslastung aller Teams. Mitarbeitende, Kunden und den offenen Bedarf sieht sie schon heute in allen Teams; das bleibt so und wird festgeschrieben.
- **Eigenes Team vorausgewählt:** Dienstplan, Urlaubskalender, Übersicht und Auslastung öffnen für eine Teamleitung mit dem eigenen Team als Filter. Ein anderes Team oder „Alle Teams“ wählt sie selbst.
- **Schreiben bleibt im eigenen Team:** Serien anlegen, ändern und beenden, Bedarf einplanen, Vertretungen und Verschiebungen, Absagen und Korrekturen, Leistungsfreigabe, Urlaubsfreigabe und Fahrtkosten bleiben auf das eigene Team beschränkt. Fremde Serien und Einsätze erscheinen ohne Bearbeiten-Aktionen.
- **Assistent und MCP:** Lesende Werkzeuge folgen der REST-API und zeigen einer Teamleitung alle Teams; planende und freigebende Werkzeuge bleiben im eigenen Team.
- **Rollen:** Die drei Ebenen bilden sich so auf die bestehenden Systemrollen ab:

  | Ebene                     | Systemrolle                                  | Lesen        | Schreiben    |
  | ------------------------- | -------------------------------------------- | ------------ | ------------ |
  | 1. Geschäftsführung       | `geschaeftsfuehrung` (und `buero`, „Admin“) | alle Teams   | alle Teams   |
  | 2. PDL                    | `pdl`                                        | alle Teams   | alle Teams   |
  | 2. Teamleitung            | `teamleitung`                                | **alle Teams** (neu) | eigenes Team |
  | 3. Ausführende            | `betreuungskraft`                            | nur Eigenes  | nur Eigenes  |

  Für `geschaeftsfuehrung`, `buero`, `verwaltung`, `pdl`, `betreuungskraft` und `kunde` ändert sich nichts.

## Szenarien

Capability `teamuebergreifende-einsicht` (neu):

1. Dienstplan eines anderen Teams ansehen
2. Einsatz eines anderen Teams öffnen
3. Urlaubskalender aller Teams
4. Mitarbeitende und Kunden aller Teams
5. Offener Bedarf aller Teams
6. Übersicht und Auslastung eines anderen Teams
7. Eigenes Team ist vorausgewählt
8. Fremde Serie nur lesen
9. Keine Vertretung in einem anderen Team
10. Fremden Urlaubsantrag sehen, nicht freigeben
11. Fahrten bleiben im eigenen Team
12. Anhänge fremder Einsätze bleiben verborgen
13. PDL sieht und plant alle Teams
14. Betreuungskraft sieht nur Eigenes

Capability `mcp-schnittstelle` (geänderte Anforderung „Lesende Tools für Zeiträume, Abrechnungen, Abwesenheiten und Kunden“):

15. Teamleitung und fremdes Team (neuer Inhalt: Einsätze, Anträge und Urlaubskonto des fremden Teams sind lesbar, Fahrtkostenabrechnungen nicht)

Capability `assistent` (geänderte Anforderung „Rollenparität“):

16. Teamleitung fragt nach einem anderen Team

Unverändert bleibt das Szenario „Teamleitung plant nur ihr Team ein“ in `betreuungsbedarf`.

## Nicht-Ziele

- **Pflegedokumentation der Tagespflege:** Nahbar hat heute keine Tagespflege und keine Pflegedokumentation. Kommt sie, gilt die teamübergreifende Einsicht für sie ausdrücklich nicht; ihre Leserechte legt die spätere Änderung fest.
- Keine teamübergreifenden Schreibrechte für die Teamleitung, auch nicht für den Bedarf einzelner Kunden über den heutigen Stand hinaus.
- Keine neue Rolle und keine neue Berechtigung; nur die Reichweite einzelner Grants der Systemrolle `teamleitung` ändert sich.
- Keine Änderung an eigenen Rollen, die ein Mandant angelegt hat; sie behalten ihre Reichweiten.
- Keine Datenbank-Policies je Team; die Prüfung bleibt in der API.

## Offene Fragen

Annahmen, die Matthias bestätigen soll:

1. **Nur Einsicht, kein Schreiben:** Matthias sprach von „Einsichten“. Die Spec öffnet deshalb nur das Lesen. Planen, Bedarf einplanen, Vertretungen und Freigaben bleiben im eigenen Team, wie das Szenario „Teamleitung plant nur ihr Team ein“ es schon festlegt.
2. **Fahrten und Fahrtkostenabrechnungen** zeigen Wohnorte und Wege einzelner Mitarbeitender. Sie bleiben für die Teamleitung im eigenen Team.
3. **Anhänge** (Fotos, Sprachmemos) fremder Einsätze bleiben verborgen; sie sind am nächsten an einer Dokumentation. Die Einsatzdaten selbst (Zeit, Kunde, Leistung, Status) sind sichtbar.
4. **PDL bleibt, wie sie ist:** Die PDL sieht und plant heute schon alle Teams. Matthias stellt sie auf eine Ebene mit der Teamleitung; die Spec schränkt ihre Schreibrechte trotzdem nicht ein.
5. **Übersicht mit Umsätzen:** Die Übersicht einer Teamleitung zeigt heute Rechnungssummen ihres Teams. Mit „Alle Teams“ sieht sie die Summen des ganzen Betriebs. Ist das gewollt?

## Auswirkungen

- **API:** Grants der Systemrolle `teamleitung` in `permissions.go` und der Spiegel in `access.dart`; einzelne Handler, die einen Lesepfad über einen Schreib-Grant prüfen; Werkzeuge in `tools_read.go`.
- **App:** Teamfilter mit eigenem Team als Vorgabe; Bearbeiten-Aktionen für fremde Serien und Einsätze ausblenden.
- **Specs:** Szenarien in offenen Changes, die das alte Leseverhalten festschreiben, werden im Build-PR mit ihren Tests umgeschrieben (Liste im Design).
- **Daten und Betrieb:** keine Migration, kein neuer Dienst, keine Umgebungsvariable.
