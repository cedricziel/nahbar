# Proposal

## Why

Matthias plant heute in einer Excel-Tabelle (Reiter „ab 09 26“). Links stehen die Betreuungskräfte mit ihrer Wochenstundenzahl (Soll) und den Plus- und Minusstunden nach Planstand, in der Mitte je Wochentag ihre Besuche mit Kunde, Stunden und Uhrzeit, rechts das „Ist“, die eingeplanten Stunden der Woche. Die Plus- und Minusstunden rechnet Matthias über beide Wochen: (Ist A + Ist B) − 2 × Soll. Die Tabelle ist in eine gerade und eine ungerade Woche geteilt. Zu A24 hat er geantwortet (`docs/feedback/2026-12-09-matthias-video.md`):

> **A24** Soll Nahbar Ihre Excel-Planung mit gerader und ungerader Woche nachbilden, oder reichen 14-tägige Serien plus Soll-Ist je Kraft? Wie soll die Fahrzeit dazukommen: per Routenplaner oder pauschal je Einsatz?
> Antwort: „Die Excel-Planung ist schon in zwei Wochen geteilt, damit man die Wochen gleichmäßig bebuchen kann. Fahrzeit: keine Antwort.“

Cedric (Produkt) hat daraus den Auftrag formuliert: „Wir brauchen eine Auslastungsplanung. Sie soll ermöglichen, Kunden, die mit Bedarf eingetragen sind, Mitarbeitern bzw. deren Touren zuzuordnen. […] Es wäre super, wenn der Bedarf links angezeigt würde und man ihn in freie Slots ziehen kann. Intelligente Vorschläge inline aufgrund von Zeit und Weg wären noch besser.“

Abgleich mit dem Code:

- `zwei-wochen-planer` (Spec gemergt, Bau läuft) zeigt Soll, geplant und erbracht je Kraft für Woche A und B als Tabelle. Besuche, Touren und Lücken zeigt er nicht. Geplant wird dort nicht.
- Der offene Bedarf (`GET /care-demand/open`) und das Einplanen (`POST /clients/{id}/care-demand/series`) gibt es. Mit `bedarf-einsaetze` (Spec gemergt in #633, Bau steht aus) rechnen beide je Bedarfseinsatz.
- Die Vorschläge beim Einplanen (`careCandidates`) und bei der Vertretung (`rankSuggestions`, `apps/api/internal/api/suggestion_ranking.go:40`) kennen Wünsche, Bekanntheit und Konflikte, aber weder Uhrzeit-Lücken noch Wege.
- Entfernungen rechnet `apps/api/internal/travel` schon: über OSRM, wenn `OSRM_URL` gesetzt ist, sonst Luftlinie mal Umwegfaktor.
- Ab einem Datum umplanen kann `POST /assignments/{id}/split`; vergangene Besuche bleiben dabei unverändert.
- Verfügbarkeit („nicht freitags“) und Höchststunden einer Kraft kennt Nahbar nicht.

## What Changes

- **Planungstafel:** eine neue Seite unter der Auslastung. Sie hat eine Zeile je Kraft mit Soll (Wochenstunden), dem Ist je Woche A und B (eingeplante Stunden), den Plus- und Minusstunden (Ist A + Ist B − 2 × Soll, negativ rot) und der Verfügbarkeit. Die Spalten sind Montag bis Freitag in Woche A und Woche B. Der Schalter „Wochenende anzeigen“ blendet Samstag und Sonntag ein; er ist anfangs aus. Besuche am Wochenende zählen immer mit. Jede Zelle zeigt die Tour des Tages: Besuche nach Uhrzeit mit Kunde, Dauer und Zeit.
- **Bedarf links:** Jeder ungedeckte Bedarfseinsatz erscheint als ziehbare Karte. Sie zeigt Kunde, Rhythmus, Dauer, Wunschzeit, Stammkraft und Ort.
- **Karte in eine Zelle ziehen:** Das legt nach Bestätigung eine Serie an. Wöchentlich gilt sie für Woche A und B, 14-tägig nur für die Woche, in die die Karte fiel. Die Uhrzeit kommt aus dem Bedarfseinsatz oder aus der ersten passenden Lücke der Tour. Konflikte prüft Nahbar schon beim Ziehen. Ist, Plus- und Minusstunden und offener Bedarf ändern sich sofort.
- **Eintrag verschieben:** Ein Besuch einer Serie lässt sich zu einer anderen Kraft oder an einen anderen Tag ziehen. Die Serie wird ab einem gewählten Datum umgeplant, frühestens ab heute. Vergangene Besuche bleiben unverändert.
- **Angaben je Zelle:** Sobald Nicole eine Karte aufnimmt, prüft Nahbar alle Zellen und hebt die möglichen gleich hervor. Jede zeigt, ob die Kraft den Kunden kennt, die passende Uhrzeit, den Umweg und die Stunden bis zum Soll („Stammkraft, passt 10:15–12:15, +4 km Umweg, 3 Std. bis Soll“). Gesperrte Zellen nennen ihren Grund. Eine Rangfolge gibt es nicht, die Teamleitung entscheidet (Entscheidung vom 28. Dezember 2026).
- **Verfügbarkeit und Höchststunden je Kraft:** Wochentage, an denen eine Kraft nicht verfügbar ist, ein kurzer Planungshinweis („ganzer Tag“) und optional Höchststunden je Woche.
- **Schmale Bildschirme:** Unter 1280 px zeigt Nahbar einen Listenmodus ohne Ziehen. Dort plant man über „Einplanen“ an der Karte und die Liste der möglichen Zellen, geordnet nach Kraft und Tag.

## Nicht-Ziele

- Nahbar ordnet die möglichen Zellen nicht nach Eignung, nennt keine beste und wählt keine vor. Die Vertretungsvorschläge (`vertretungsvorschlag`) behalten ihre Reihenfolge.
- Nahbar optimiert den Gesamtplan nicht selbst. Es legt keine Serie ohne Bestätigung an und verschiebt keine von sich aus.
- Bearbeiten in Excel-Form: keine freien Zellen, keine Formeln, keine Spalten, die man selbst anlegt.
- Import der Excel-Planung. Das wäre ein möglicher späterer Schritt über den Serienimport (`csv-import`).
- Ziehen auf schmalen Bildschirmen und auf Touch-Geräten unter 1280 px.
- Fahrzeit als bezahlte Arbeitszeit oder in der Abrechnung. Die Umwege sind nur eine Angabe je Zelle; A24 zur Fahrzeit ist unbeantwortet.
- Tägliche, monatliche und „nach Bedarf“-Einsätze ziehen. Ihre Karten öffnen das bestehende Einplanen.
- Einzelbesuche ohne Serie verschieben. Sie erscheinen auf der Tafel, umgeplant werden sie weiter im Dienstplan.
- Minijob-Grenzen: Die Frage ist offen. Die Höchststunden sind ein freier Wert.

## Capabilities

### New Capabilities

- `auslastungsplanung`: Planungstafel je Kraft und Tag für Woche A und B, offener Bedarf als Karten, Serien anlegen und verschieben durch Ziehen, Angaben je Zelle zu Zeit, Weg und Stunden ohne Rangfolge, Verfügbarkeit und Höchststunden je Kraft, Listenmodus.

### Modified Capabilities

Keine. Die Tafel nutzt das Wochenpaar und die Soll-Rechnung aus `zwei-wochen-planer` sowie die Deckung und das Einplanen aus `betreuungsbedarf` (nach `bedarf-einsaetze`), ohne deren Verhalten zu ändern.

## Impact

- **Backend:** Migration 086 für Verfügbarkeit und Höchststunden. Neue Routen `GET /utilization/board` und `POST /utilization/board/suggestions`. `POST /clients/{id}/care-demand/series` erhält einen optionalen Rhythmus für ziehbare Karten. `POST /assignments/{id}/split` liefert mit `?board=` die geänderten Zeilen. Die reservierte Nummer 087 bleibt frei.
- **Frontend:** Route `/utilization/board`, gemeinsame Komponenten `PlanningBoard` und `DemandCard`, Felder für Verfügbarkeit im Mitarbeiterformular.
- **Deployment:** eine Migration, keine neue Umgebungsvariable. `OSRM_URL` bleibt optional. Der Hive-Compose-Stack bleibt unverändert.
- **Abhängigkeiten:** `zwei-wochen-planer` (Wochenpaar, Soll je Woche) und `bedarf-einsaetze` (Bedarfseinsätze, Migration 083) müssen vorher gebaut sein.
