> Verbindlich für Agenten: [`.claude/skills/ui-components/SKILL.md`](../.claude/skills/ui-components/SKILL.md) — eine Implementierung je Komponente mit Varianten, inklusive Tabellen-Standard.

# Oberfläche

## Abstände, Ecken und Icons

Verwende die folgenden Skalen aus `apps/app/lib/theme.dart`. Alle Maße sind
logische Pixel.

| Einsatz | Token und Werte |
| --- | --- |
| Innenabstände und Lücken | `AppSpacing`: `xs` (4), `sm` (8), `md` (12), `lg` (16), `xl` (24), `xxl` (32) |
| Einheitlich gerundete Ecken | `AppRadius`: `sm` (8), `md` (10), `lg` (12), `xl` (18) |
| Explizite Icon-Größen | `AppIconSize`: `sm` (16), `md` (18), `lg` (20), `xl` (24) |

Ersetze beim Bearbeiten eines Widgets passende Literale durch gleich große
Tokens. Behalte vorhandene Maße außerhalb der Skalen bei. Wenn du Darstellung
oder Verhalten einer lokalen Komponente änderst, führe vorhandene Kopien in der
gemeinsamen Implementierung zusammen. Senke das Lint-Budget, sobald weniger
Literale in `EdgeInsets.all`, `BorderRadius.circular` oder `Icon(size: …)`
verbleiben.

## Seitenrand und Seitentitel

Jede Büro-Seite rückt ihren Inhalt mit `context.pagePadding` (`PageInsets` in
`theme.dart`) ein: 24 Pixel, unter 600 Pixeln Breite (`compactWidth`) 16 Pixel.
`NahbarTable` verwendet denselben Wert (`context.pageGutter`), damit Tabellen
und andere Seiten an derselben Kante beginnen. Schreibe kein `24`, `16` oder
`AppSpacing.xl` an den äußeren Scroll-Container einer Seite; das Lint „hand-set
page gutters“ schlägt dort an.

Der Seitentitel steht nur im `PageHeader`. Die Kopfleiste der `AdminShell`
enthält globale Bedienelemente (Suche, Monat, Sync, Benachrichtigungen, Konto)
und links einen kleinen, gedämpften Pfad wie „Abrechnung › Rechnungen“ aus
`NavEntry.breadcrumb`, keinen zweiten Titel.

Texte in Schaltflächen leitest du aus dem Theme ab (`textTheme.labelLarge`),
nicht aus einem nackten `TextStyle`; sonst fehlt die Schriftfamilie.

## Kundenkopf

Die Kundenakte verwendet `PageHeader.record`: ein farbiges Band mit rundem Foto,
den Angaben zur Person, dem Status und den Aktionen. Kopf und Reiter
(`RecordTabs`) stehen über dem Scroll-Bereich und bleiben sichtbar. Unter
`detailHeaderWideWidth` (760 Pixel) Breite oder `recordHeaderMinHeight`
(600 Pixel) Höhe erscheint die kompakte Form. Was sie weglässt, steht dann
zuoberst in der Übersicht. Die Reiter sind gleich breit; unter
`recordTabMinWidth` (116 Pixel) je Reiter lässt sich die Leiste verschieben.

## Auswahlfelder

Verwende in der Flutter-App `SearchSelect<T>`, sobald ein Feld mehr als fünf mögliche Optionen hat. Das gilt auch für datenabhängige Listen und Filter, die bei kleinen Datenbeständen gerade weniger Einträge zeigen.

Feste Auswahlen mit zwei bis fünf Einträgen können beim bisherigen Steuerelement bleiben. Kalenderbezogene Monats- und Wochentagsauswahlen sowie die feste Kanalauswahl behalten ihre spezialisierten Steuerelemente.

Beschrifte jedes Suchfeld. Biete bei optionalen Auswahlen einen passenden Eintrag zum Zurücksetzen an, etwa „Alle Teams“ oder „Kein Kostenträger“. Prüfe das Feld mit Tastatur und bei 320 Pixeln Breite.

## Datum und Uhrzeit

Verwende `DateField` für einzelne Tage und `TimeField` für Uhrzeiten. Beide
öffnen die deutschen Material-Dialoge mit Tastatureingabe. `TimeField` zeigt
Uhrzeiten im 24-Stunden-Format.

- Setze `firstDate` und `lastDate`, wenn das Formular eigene Datumsgrenzen hat.
  Beide Grenztage sind auswählbar.
- Übergib die aktuelle Auswahl als `value`. Für ein leeres Feld kannst du mit
  `initialDate` oder `initialTime` festlegen, wo sich der Dialog öffnet.
- Setze `clearable`, wenn ein Wert entfernt werden darf. Das Feld meldet
  dann `null` über `onChanged`. Übergib Validierungsmeldungen als `errorText`.

## Tabellen

`NahbarTable<T>` ist die gemeinsame Tabelle. Die Kundenliste verwendet sie
für Kunde, Kennung, Pflegegrad, Telefon, Versichertennummer, Kostenträger
und Status.

- Definiere Darstellung, Vergleich und Filterwerte mit `NahbarTableColumn<T>`.
  `pageFilter` kombiniert die Seitensuche mit den Spaltenfiltern.
- Mit `filterMatch` filtert eine Spalte nach eingegebenem Text. Nutze
  `containsText`, für Telefonnummern `containsPhone`: „+49 170 1234567“ findet
  auch „0170/123 45 67“.
- Auf breiten Bildschirmen öffnet ein Filtersymbol in der Überschrift den
  Filter der Spalte. Aktive Filter stehen als Chips über der Tabelle.
- Auf schmalen Bildschirmen bleiben die `pageFilters` (Suche, Zeitraum, Team)
  sichtbar. Sobald `NahbarTable` ihre Zeilen als Karten zeigt und die Filter
  nicht in eine Zeile passen, klappt sie die Spaltenfilter hinter die
  Schaltfläche „Filter“. Sie nennt die Anzahl der aktiven Filter; deren Chips bleiben
  sichtbar. Baue dafür nichts Eigenes in einer Seite.
- `summary` und `export` erhalten alle gefilterten und sortierten Zeilen.
  Beim Scrollen gibt die Tabelle jeweils weitere 50 Zeilen frei. Die
  Die Zusammenfassung schließt die Tabellenkarte ab (gleiche Kanten und
  Einrückung wie die Zeilen) und bleibt am unteren Rand der Karte sichtbar.
  Mit `NahbarTableColumn.summary` steht jede Summe unter ihrer Spalte; die
  Liste `summary` gilt für schmale Bildschirme. Inhalt unter der Tabelle
  (`footer`) folgt unterhalb der Karte und trennt Zeilen und Summe nie.
- Zwischen den Zellen liegt in Überschriften, Zeilen und Summe derselbe
  Abstand (`AppTable.columnGap`). Text steht in `EllipsisText`: eine Zeile,
  bei Platzmangel mit Auslassungspunkten und dem vollen Text als Tooltip.
  Zellen nutzen die gemeinsame Schrift; `emphasis` hebt die eine Hauptspalte
  hervor.
- Beträge, Kilometer, Stunden und Anzahlen sind `numeric: true`:
  Überschrift, Zellen und Summe stehen rechtsbündig mit gleich breiten Ziffern.
- Aktionen einer Zeile stehen in `NahbarTableColumn.actions(width: …)`. Die
  Spalte hat keine Überschrift, und die Aktionen beginnen in jeder Zeile an
  derselben Stelle. Eine Aktion nur mit Symbol braucht einen Tooltip.
- Passt eine Überschrift nicht in ihre Spalte, erscheint `shortLabel`.
- Setze die Tabelle in einen Bereich mit begrenzter Höhe. Auf schmalen
  Bildschirmen zeigt sie die Spalten als Karten. Übergib den
  `ExportButton` aus `headerBuilder` an den `PageHeader`.

## Fortschritt, Filter und Rückmeldungen

- Übergib `SoftProgress` einen Prozentwert zwischen 0 und 100. Verwende
  `SoftProgress.loading()`, solange der Fortschritt unbekannt ist. Für die
  schmale Anzeige beim Aktualisieren setze `height: 2`.
- Verwende `StatusChip.filter` für einen umschaltbaren Filter. Übergib den
  Auswahlzustand als `selected` und aktualisiere ihn in `onSelected`.
- Filter über einer Tabelle (`FilterDropdown`, `FilterSearchSelect`,
  `StatusChip.filter`) sind gleich hoch wie der Export-Button
  (`AppControlHeight.filter`) und haben dieselbe Schrift.
- Zeige einen Zeitraum mit `dateRangeDe`, zum Beispiel „01.–30.11.2026“. Das
  Jahr steht immer dabei.
- Verwende `ExportButton` für dateibasierte Listenexporte. Der Button erstellt
  die Datei beim Antippen. Direkte Downloads von Anhängen laufen über
  `AppState.download`.
- Verwende `showNotice` für kurze Rückmeldungen. Wähle mit `NoticeKind`
  Erfolg, Fehler oder Information. Mit `onAction` erscheint die Aktion
  „Rückgängig“. Setze `actionLabel` für eine andere Aktion. Übergib Warnungen
  mit `warnings`, damit sie länger sichtbar und schließbar sind.

## App-Routen

Die Tabelle nennt die Berechtigung zum Öffnen einer Seite. Daten und Aktionen
prüfen ihre eigenen Berechtigungen. Wo kein Bereich steht, genügt der kleinste
vergebene Bereich. Datumswerte erwarten `JJJJ-MM-TT`, Monatswerte `JJJJ-MM`.
**Neu** kennzeichnet die beim Routen-Audit hinzugekommenen Pfade.

| Pfad | Ansicht | Berechtigung |
| --- | --- | --- |
| `/`, `/login` | Anmeldung | Öffentlich. `/` leitet weiter. |
| `/passwort-festlegen?token=` | Passwort festlegen | Öffentlich. Das Speichern erfordert ein gültiges Token. |
| `/field` | Feld-App, Heute | `einsaetze.durchfuehren` |
| **Neu** `/field/week?date=` | Feld-App, Woche des Datums | `einsaetze.durchfuehren` |
| **Neu** `/field/profile` | Feld-App, Profil | `einsaetze.durchfuehren` |
| **Neu** `/field/sync-conflicts` | Sync-Konflikte | `einsaetze.durchfuehren` |
| `/visits/:id` | Einsatzdetails | `einsaetze.durchfuehren` |
| `/betreuung` | Meine Betreuung | Kundenzugang |
| `/dashboard` | Übersicht | `uebersicht.lesen:team` |
| `/termine?client=` | Termine | `einsaetze.lesen:team` |
| `/clients`, `/clients/:id?tab=` | Kundenliste, Kundenakte. `tab` ist `uebersicht` (Vorgabe), `stammdaten`, `kontakte`, `budgets`, `dokumente` oder `verlauf`; ein unbekannter oder nicht erlaubter Reiter zeigt die Übersicht. | `klienten.lesen:alle` |
| `/budgets?client=` | Budgetsteuerung. Mit `client` nur dieser Kunde, „Alle Kunden“ setzt zurück; eine unbekannte ID zeigt alle mit dem Hinweis „Kunde nicht gefunden“. | `klienten.lesen:alle` und Modul `abrechnung` |
| **Neu** `/payers`, `/payers/:id`, `/payers/new` | Kassen & Kostenträger: Liste mit Zahl der Kunden, Detailseite mit Anschrift, Budgets und Ansprechpartnern, neuer Kostenträger. Der frühere Pfad `/settings/payers` leitet hierher. | `klienten.lesen:alle`, bearbeiten und anlegen mit `kataloge.bearbeiten` |
| `/employees`, `/employees/:id` | Mitarbeitendenliste und -details | `mitarbeitende.lesen:alle` |
| `/schedule` | Dienstplan. Query `date`, `team`, `employee`, `client`, `service`, `status`. | `dienstplan.lesen` |
| `/schedule/open-demand` | Offener Bedarf: Kunden, deren Serien den Betreuungsbedarf in einer Woche nicht decken. Query `week`. | `dienstplan.lesen` |
| `/schedule/open-demand/:clientId` | Bedarf einplanen: Wochentage, Beginn, Datum und Startwoche wählen, dann eine Betreuungskraft aus den Vorschlägen; legt je Wochentag eine Serie an. Query `week`. | `dienstplan.bearbeiten` |
| `/utilization` | Auslastung. Query `month`, `team`, `location`. | `dienstplan.lesen` |
| `/utilization/two-weeks` | Auslastung „Zwei Wochen“: Woche A und B nebeneinander. Query `week`, `team`, `location`. | `dienstplan.lesen` |
| `/utilization/board` | Auslastung „Planungstafel“: offener Bedarf als Karten, Kräfte mit Touren für Woche A und B. Query `week`, `team`, `location`. | `dienstplan.lesen` |
| `/vacation?view=&year=` | Urlaub und Abwesenheit. `view=jahr` zeigt den Jahresplaner (eine Zeile je Mitarbeitende, eine Spalte je Tag) für `year` (Vorgabe: das aktuelle Jahr), ohne `view` den Monatskalender. | `abwesenheiten.lesen:team` |
| `/day-review?date=&view=` | Tagesprüfung. `view=zeitstrahl` zeigt Soll und Ist je Betreuungskraft als Zeitstrahl mit der Tabelle „Soll und Ist“ darunter, ohne `view` die Liste. Ist-Balken lassen sich ziehen (Maus direkt, Touch nach langem Druck); das Loslassen öffnet „Zeiten korrigieren“ mit den neuen Zeiten. | `leistungen.freigeben:team` |
| `/proofs?month=` | Fehlende Unterschriften | `leistungen.freigeben:team` |
| `/month-release?month=` | Monatsfreigabe | `leistungen.freigeben:team` |
| `/invoices` | Rechnungen. Query `status`, `client`, `team`, `location`. | `rechnungen.lesen:alle` |
| `/invoices/:id` | Rechnungsdetails | `rechnungen.lesen:alle` |
| `/billing-run?month=` | Monatsabrechnung | `rechnungen.erstellen` |
| `/dunning` | Mahnwesen | `mahnungen.lesen` |
| `/travel?month=` | Fahrtkosten | `fahrten.lesen:team` |
| `/assistant` | Assistent | `uebersicht.lesen:team` und Modul `assistent` |
| `/settings` | Einstellungen, erster verfügbarer Reiter | `uebersicht.lesen:team` |
| **Neu** `/settings/services` | Leistungen und Preise | `uebersicht.lesen:team` |
| **Neu** `/settings/client-choices` | Kundenlisten: Aufgaben, Besonderheiten und Herkunft für das Erstgespräch | `uebersicht.lesen:team` und `klienten.lesen`, bearbeiten mit `kataloge.bearbeiten` |
| **Neu** `/settings/tenant`, `/settings/billing` | Mandant, Rechnungsdaten | `uebersicht.lesen:team` |
| **Neu** `/settings/privacy` | Datenschutz: Aufbewahrungsfristen, „Chatnachrichten“ (Frist in Monaten, leer heißt unbegrenzt) und „Chat durchsuchen“. Die beiden Chat-Karten erscheinen nur mit Anmeldung. | `uebersicht.lesen:team`, Fristen ändern mit `mandant.verwalten`, „Chat durchsuchen“ nur mit `datenschutz.verwalten` |
| **Neu** `/settings/users` | Benutzer und Zugänge | Anmeldung, `uebersicht.lesen:team` und `zugaenge.verwalten` |
| **Neu** `/settings/webhooks` | Webhook-Liste | Anmeldung, `uebersicht.lesen:team` und `webhooks.verwalten` |
| `/settings/webhooks/:id` | Webhook-Details | `webhooks.verwalten` |
| **Neu** `/settings/mileage`, `/settings/dunning` | Fahrtkosten, Mahnwesen | `uebersicht.lesen:team` und das jeweilige Modul `fahrtkosten` bzw. `mahnwesen` |
| **Neu** `/settings/accounting` | Buchhaltung | `uebersicht.lesen:team` und `buchhaltung.exportieren` |
| `/settings/modules` | Module | `module.verwalten` |
| `/settings/roles` | Rollen | `rollen.verwalten`. Der Reiter setzt eine Anmeldung voraus. |
| `/settings/changes` | Änderungsprotokoll | `aenderungen.lesen` |
| **Neu** `/settings/changes/access` | Zugriffsprotokoll. Query `from`, `to`, `userId`, `status`, `route`, `entityId`. | Anmeldung und `aenderungen.lesen` |

### Dialoge und eingebettete Ansichten

Diese Abläufe öffnen sich als Dialog über der Ausgangsseite und behalten dort
ihren Entwurf oder das ausgewählte Objekt.

- Kunden und Mitarbeitende anlegen oder bearbeiten, das Foto eines Kunden
  hochladen, ersetzen oder entfernen (Auswahl der Datei und Bestätigung der
  Einwilligung; geöffnet über den Avatar im Kopf der Kundenseite), Leistungen
  pflegen, bei einem Kostenträger eine neue Stelle für Rechnungen erfassen, Benutzer einladen, Rollen zuweisen und Webhooks einrichten.
- Den CSV-Import mit Zuordnung, Vorschau und Bestätigung durchführen (S19).
- Passwortrücksetzung anfordern oder Passwort ändern (S16), MCP-Zugang verwalten.
- Rechnungen erstellen, exportieren oder stornieren, Mahnungen und
  Fahrtkostenabrechnungen erzeugen.
- Einsätze erfassen, korrigieren, absagen oder vertreten, Abwesenheiten
  beantragen, Unterschriften oder Anhänge erfassen sowie Archivierung und Löschung
  bestätigen. Datumsauswahl, Suche, Hinweise und Bestätigungen bleiben temporär.
- Datenauskunft herunterladen. Der Dialog weist vorher auf den Chat hin: bei
  Mitarbeitenden auf mögliche Angaben über Dritte in ihren Nachrichten, bei
  Kunden darauf, dass Nachrichten über sie in der Auskunft fehlen.
- Einen gesperrten Zugang ohne Mitarbeiter- oder Kundendatensatz anonymisieren,
  über das Menü der Zeile unter „Benutzer“, bestätigt mit dem Namen des Zugangs.
  Der Eintrag erfordert `datenschutz.verwalten` und erscheint nur bei Zugängen,
  die man verwalten darf.
- Eine Aufbewahrungsfrist für Chatnachrichten einstellen oder verkürzen, nach
  Bestätigung, weil auch vorhandene Nachrichten gelöscht werden.

Bei Kunden bieten Datenauskunft und Löschdialog mit `datenschutz.verwalten` die
Schaltfläche „Chat durchsuchen“. Sie öffnet `/settings/privacy` und trägt den
Nachnamen als Suchbegriff ein, bei weniger als drei Zeichen den vollen Namen. Die
Suche startet erst nach Angabe des Anlasses. Der Name geht über `extra` von
`go_router` mit, nicht über den Pfad oder die Query. Schreibe Namen von Personen nie
in eine Route.

Verlauf und Versionsvergleich, Arbeitstag, Kundenabwesenheiten und
Kundendokumente, Kontaktdaten und Anhänge am Einsatz sowie verbundene Apps
sind eingebettete Ansichten. Dasselbe gilt für die Karten und Listen auf
„Meine Betreuung“, die Auslastungsdetails im Dialog und die Kalenderdetails
unter „Urlaub“. `AdminShell` liefert die Büro-Navigation für die Seiten: „Übersicht“, die Gruppen „Kunde“, „Abrechnung“ und „Mitarbeiter“ mit Überschrift (in der schmalen Seitenleiste als Trennlinie), darunter „Assistent“ und „Einstellungen“. „Budgetsteuerung“ steht eingerückt unter „Kunden“. `/clients/:id` liegt in der Shell und hebt „Kunden“ hervor.
