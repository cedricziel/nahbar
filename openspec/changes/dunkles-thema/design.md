# Design

## Ausgangslage

Gezählt auf `origin/main` am 10.12.2026 in `apps/app/lib` ohne `theme.dart`:

| Form                                           |  Anzahl | Dateien |
| ---------------------------------------------- | ------: | ------: |
| `NahbarColors.*` (feste `static const`-Farben) |     682 |      72 |
| `Colors.*` außer `Colors.transparent`          |     104 |      23 |
| `Color(0x…)`                                   |      12 |       8 |
| **Summe**                                      | **798** |         |

Die meisten festen Farben stehen in `screens/field.dart` (65 + 26 + 3), `screens/schedule.dart` (58 + 6 + 1) und `widgets.dart` (49 + 3 + 1). `design_system_lint_test.dart` zählt heute nur `Color(0x` mit Budget 12. `AppText.small` und `AppText.label` tragen `NahbarColors.muted` fest im Stil; `theme.dart` setzt `fillColor: Colors.white` und `foregroundColor: Colors.white` direkt.

Farbbedeutungen, die heute schon dunkel sind: die Seitenleiste (`tealDark`, Text `Colors.white70`/`white38`), der Verlauf der Anmeldeseite und der Rahmen der Feld-App auf breiten Bildschirmen (`#0B3B36`, `#082B27`, `#9FE3D6`).

In der App gibt es keine Diagrammbibliothek; Auslastung und Dashboard zeichnen Balken aus `Container`n mit Tokenfarben. PDFs entstehen ausschließlich in `apps/api/internal/pdf` (`invoice.go`, `proof.go`, `proof_sheet.go`, `dunning.go`, `travel.go`); die App lädt sie herunter und zeigt sie nicht selbst an. Die Unterschrift nutzt das Paket `signature` mit `penColor: NahbarColors.ink` auf `NahbarColors.paper`.

## Entscheidungen

### Farbrollen als ThemeExtension

`theme.dart` bekommt `NahbarPalette extends ThemeExtension<NahbarPalette>` mit den Rollen der Spezifikation und zwei Instanzen `NahbarPalette.light` und `NahbarPalette.dark`. Zugriff über `extension NahbarPaletteContext on BuildContext { NahbarPalette get colors; }`, also `context.colors.rose`. Die Namen der Rollen bleiben die heutigen Tokennamen (`teal`, `amber`, `rose`, `blue`, `green`, `violet`, `ink`, `muted`, `border`, `sand`, `paper`, `surface` und die `…Soft`-Varianten), damit die Umstellung mechanisch bleibt: `NahbarColors.rose` wird `context.colors.rose`. Neu kommen Rollen hinzu, die heute als Material-Konstante oder Literal auftreten:

| Rolle                                                      | Ersetzt                                                   | Hell                      | Dunkel                  |
| ---------------------------------------------------------- | --------------------------------------------------------- | ------------------------- | ----------------------- |
| `onAccent`                                                 | `Colors.white` auf Teal-Knöpfen                           | `#FFFFFF`                 | `#0B1F1C`               |
| `sidebar`, `onSidebar`, `onSidebarMuted`, `onSidebarFaint` | `tealDark`, `white70`, `white60`, `white38`               | gleich in beiden Themen   | gleich in beiden Themen |
| `sidebarAccent`                                            | `#9FE3D6`                                                 | `#9FE3D6`                 | `#9FE3D6`               |
| `fieldFrame`, `fieldFrameEdge`                             | `#0B3B36`, `#082B27`                                      | gleich                    | gleich                  |
| `brandGradient`                                            | Verlauf der Anmeldeseite                                  | gleich                    | gleich                  |
| `chatBubble`                                               | `#F4F2EC` im Assistenten                                  | `#F4F2EC`                 | `#1F2A27`               |
| `amberInk`, `roseInk`, `tealInk`                           | `#6B3A08`, `#7A1230`, `#0B4F49` (Text auf weicher Fläche) | heutige Werte             | helle Varianten         |
| `scrim`                                                    | `Colors.black26`/`black38`                                | gleich                    | `#000000` mit 50 %      |
| `chartSeries` (Liste)                                      | Balkenfarben der Auslastung                               | teal, blue, violet, amber | dunkle Gegenstücke      |
| `tableStripe`, `tableSummary`                              | heute `paper` und `surface` in `nahbar_table.dart`               | gleich                    | `#1D2725`, `#232E2B`    |

Die Ampelfarben der Planungstafel (`auslastungsplanung`) sind die Rollen `green`, `amber`, `rose` und ihre `…Soft`-Varianten; die Tafel bringt keine eigenen Farben mit.

Die Unterschriftsfläche hat eine eigene, in beiden Themen gleiche Konstante `SignaturePalette` (`ink` `#17211F`, `paper` `#FBFAF7`) in `theme.dart`, damit sie nicht versehentlich dem dunklen Thema folgt.

Verworfen: `ColorScheme` allein. Die Statusfarben (Bernstein, Rosé, Grün, Violett mit weichen Varianten) haben in `ColorScheme` keine Plätze, und `secondary`/`tertiary` würden Bedeutungen verschleiern. Verworfen auch: `NahbarColors` auf Getter umstellen, die einen globalen Modus lesen; das bräche `const`-Ausdrücke ebenso, würde aber Wechsel ohne Neuaufbau nicht zuverlässig neu zeichnen und Tests mit beiden Themen nebeneinander verhindern.

### Dunkle Werte und Kontrast

Startwerte des dunklen Themas (geprüft gegen Hintergrund `#111816` und Fläche `#1A2321`):

| Rolle    | Wert      | auf Hintergrund | auf Fläche | auf weicher Fläche |
| -------- | --------- | --------------: | ---------: | -----------------: |
| `ink`    | `#E6ECE9` |            15,0 |       13,4 |                    |
| `muted`  | `#9AA8A1` |             7,3 |        6,5 |                    |
| `teal`   | `#5EC4B6` |             8,6 |        7,7 |    6,0 (`#153A35`) |
| `amber`  | `#F5A35B` |             8,8 |        7,9 |    6,6 (`#3F2A12`) |
| `rose`   | `#FB7190` |             6,8 |        6,0 |    5,6 (`#45182A`) |
| `blue`   | `#82A8F8` |             7,6 |        6,8 |    6,0 (`#1B2A4F`) |
| `green`  | `#5CCB86` |             8,9 |        7,9 |    6,2 (`#163A24`) |
| `violet` | `#B79CF7` |             7,8 |        7,0 |                    |

Im hellen Thema verfehlen heute `amber` auf `amberSoft` (4,30), `green` auf `greenSoft` (4,41) und `muted` auf `sand` (4,37) die 4,5 : 1. Vorschlag: `amber` `#A14A06` (5,14 auf `amberSoft`), `green` `#137238` (5,29 auf `greenSoft`), `muted` `#5F6C66` (5,04 auf `sand`, 4,73 auf `tealSoft`). Der Farbeindruck bleibt, die Töne werden etwas dunkler.

`test/theme_contrast_test.dart` rechnet die relative Leuchtdichte nach WCAG 2.1 selbst (keine Abhängigkeit) und prüft für beide Paletten jede Status- und Textrolle gegen `sand`, `surface`, `paper` und ihre weiche Variante. Im dunklen Thema muss `onAccent` auf `teal` 7 : 1 erreichen, weil die Feld-App ihre Hauptknöpfe „Einsatz starten“ und „Einsatz beenden“ in Teal zeichnet; `#0B1F1C` auf `#5EC4B6` erreicht 8,2 : 1. Im hellen Thema gilt dafür AA (Weiß auf `#0F766E` 5,47 : 1); die Spezifikation verlangt 7 : 1 nur im dunklen Thema, weil eine helle Fläche draußen ohnehin besser lesbar ist.

### Darstellungsmodus

`AppState` hält `ThemeMode appearance` (Standard `ThemeMode.system`). `MaterialApp.router` bekommt `theme`, `darkTheme` und `themeMode: appState.appearance`; Flutter folgt bei `system` der Plattformhelligkeit und baut bei einem Wechsel neu, ohne Routen oder State zu verlieren.

Speicherung: `SharedPreferences` (schon Abhängigkeit, `offline_queue.dart` nutzt es) unter dem Schlüssel `appearance.<userId>` mit den Werten `system`, `light`, `dark`. Nach dem Anmelden liest `AppState` den Wert der angemeldeten Person; beim Abmelden fällt der Modus auf `system` zurück. Ein unbekannter oder fehlender Wert gilt als `system`.

**Entscheidung: nur auf dem Gerät, nicht auf dem Server.** Die passende Darstellung hängt am Gerät und an der Umgebung: dasselbe Konto nutzt das Telefon abends draußen und den Monitor im hellen Büro. Eine Serverspeicherung würde die sinnvolle Voreinstellung „System“ auf einem zweiten Gerät mit einer Wahl überschreiben, die für ein anderes Gerät getroffen wurde. Sie bräuchte außerdem einen Endpunkt, eine Migration, eine Aufnahme in Datenauskunft und Löschung (`datenschutz-betroffenenrechte`) und Tests in Go, für eine Einstellung ohne fachlichen Wert. Der Schlüssel je Person deckt geteilte Geräte ab (`geraetefreigabe`). Falls Cedric die Wahl geräteübergreifend wünscht, ist das eine spätere, getrennte Änderung.

Bedienelement: `SegmentedButton<ThemeMode>` mit „System“, „Hell“, „Dunkel“ (drei feste Werte, also kein `SearchSelect`). Orte: im Kontomenü der Shell neben „Passwort ändern“ (breit und schmal), im Profil der Feld-App (`/field/profile`), im App-Bar-Menü der Betreuungsansicht (`/betreuung`). Das Element ist eine gemeinsame Komponente `AppearanceSwitch` in `widgets.dart` und kommt ins Inventar des Skills.

### Ausnahmen

- **PDFs, Druck, Exporte:** entstehen in Go ohne Kenntnis der Darstellung; die App sendet keinen Modus. Es gibt nichts umzubauen, nur einen Test, der dies festhält (die API-Anfrage für ein PDF enthält keinen Modus). Eine künftige PDF-Vorschau in der App zeigt die Seite auf `SignaturePalette.paper`.
- **Unterschrift:** dunkle Tinte auf hellem Grund, weil (1) die gespeicherte Unterschrift in den hellen Leistungsnachweis und den Fahrtkostennachweis eingebettet wird und dort dunkel auf Weiß stehen muss; eine im Dunkeln erfasste helle Linie wäre auf dem PDF unsichtbar oder müsste invertiert werden; (2) Unterschreibende kennen Stift auf Papier, und eine helle Fläche zeigt deutlich, wo unterschrieben wird; (3) Kundinnen und Kunden sind oft älter und sehen helle Striche auf dunklem Grund schlechter. Der Rahmen und die Knöpfe „Löschen“ und „Übernehmen“ folgen dem Thema.
- **Diagramme:** folgen dem Thema über `chartSeries` und die Text- und Rahmenrollen.

### Leitplanke im Lint-Test

Neue Regeln in `test/design_system_lint_test.dart` mit Heimat `lib/theme.dart`:

| Regel                       | Muster                                    | Startbudget |
| --------------------------- | ----------------------------------------- | ----------: |
| `static colour tokens`      | `\bNahbarColors\.`                        |         682 |
| `material colour constants` | `(?<![A-Za-z_])Colors\.(?!transparent\b)` |         104 |
| `colour literals` (besteht) | `Color\(0x`                               |          12 |

`useInstead` lautet für alle drei „a role from context.colors (NahbarPalette in theme.dart)“. Die bestehende Logik (Budget darf nicht steigen, muss bei Unterschreiten sinken) bleibt. Wenn alle drei Budgets null sind, entfällt `NahbarColors` in `theme.dart`, und `static colour tokens` bleibt mit Budget 0 als Sperre stehen.

### Rendertest im dunklen Thema

`test/dark_theme_screens_test.dart` pumpt jeden Kernbildschirm mit Demo-Daten (`demo_data.dart`) in `MaterialApp(themeMode: ThemeMode.dark)` bei 320 × 640 und 1280 × 800. Er scheitert bei einer Flutter-Ausnahme (auch „A RenderFlex overflowed“). Für Lesbarkeit läuft er über alle `RenderParagraph`, nimmt die effektive Textfarbe und sucht die nächste Vorfahrfläche mit Farbe (`RenderDecoratedBox` mit `BoxDecoration.color`, `RenderPhysicalModel`/`RenderPhysicalShape`, sonst `scaffoldBackgroundColor`) und verlangt mindestens 3 : 1. Halbtransparente Flächen werden über ihre Vorfahrfläche gemischt. Golden-Bilder sind optional und nicht Teil dieser Änderung.

Bis ein Bildschirm umgestellt ist, scheitert er in diesem Test. Deshalb führt der Test eine Liste `migrated`, die jeder Slice um seine Bildschirme erweitert; der letzte Slice entfernt die Liste. So wächst die Prüfung mit der Umstellung, statt am Ende alles auf einmal zu verlangen.

### Schnitt der PRs

Jeder PR bleibt unter etwa 500 geänderten Zeilen. Die Umstellung ist mechanisch (`NahbarColors.x` → `context.colors.x`, wegfallende `const`), aber jede Datei braucht Sichtprüfung im dunklen Thema.

1. **Farbrollen und dunkles Thema:** `NahbarPalette` hell und dunkel, `buildNahbarTheme(Brightness)`, `AppText` ohne feste Farbe, Kontrasttest, die drei Korrekturen im hellen Thema, neue Lint-Regeln mit Startbudgets. `themeMode` bleibt fest auf hell, damit niemand halb umgestellte Bildschirme sieht.
2. **Wahl der Darstellung:** `AppState.appearance`, Speicherung je Person, `AppearanceSwitch` an drei Orten, Tests der Szenarien aus „Wahl der Darstellung“. Solange die Konstante `darkThemeReleased` in `theme.dart` `false` ist, bleibt der Schalter verborgen und `MaterialApp` erzwingt `ThemeMode.light`; sonst bekämen Geräte im Dunkelmodus über „System“ halb umgestellte Bildschirme. Die Tests von Slice 2 setzen die Freigabe über einen Parameter.
3. **Umstellung der festen Farben**, je Slice Budgets senken und Bildschirme in `migrated` aufnehmen:
   - 3a gemeinsame Komponenten: `widgets.dart`, `nahbar_table.dart`, `filter_bar.dart`, `date_time_fields.dart`, `search_select.dart`, `series_rhythm_fields.dart`, `day_timeline.dart`, `day_review_table.dart`, `year_planner.dart`, `budget_account_view.dart`, `budget_adjustments.dart`, `invoice_payments.dart`, `voice_memo_player.dart`, `app_update.dart`, `palette/palette_panel.dart` (rund 105 Stellen)
   - 3b Rahmen und Sitzung: `shell.dart`, `login.dart`, `password.dart`, `client_home.dart`, `signature_dialog.dart`, `travel_signature.dart`, `sync_conflicts.dart`, `global_search.dart`, `notices.dart` (rund 95 Stellen, davon 37 Material-Konstanten)
   - 3c Planung: `schedule.dart`, `termine.dart`, `two_weeks.dart`, `open_demand.dart`, `care_demand_plan.dart`, `care_demand_dialog.dart`, `day_review.dart`, `vacation.dart`, `utilization.dart` (rund 160 Stellen; bei Bedarf `schedule.dart` allein)
   - 3d Stammdaten: `dashboard.dart`, `clients.dart`, `client_*.dart`, `employees.dart`, `employee_*.dart`, `personal_data.dart`, `budgets.dart`, `history.dart`, `users.dart`, `roles.dart`, `modules.dart`, `import_wizard.dart`, `access_log.dart`, `change_log.dart`, `form_dialog.dart` (rund 150 Stellen)
   - 3e Abrechnung und Einstellungen: `invoices.dart`, `invoice_*.dart`, `billing_*.dart`, `dunning*.dart`, `travel.dart`, `trip_correction.dart`, `mileage_rate.dart`, `month_release.dart`, `proofs.dart`, `visit_*.dart`, `work_day_card.dart`, `datev_settings.dart`, `webhooks.dart`, `settings.dart`, `tenant_profile.dart`, `assistant.dart` (rund 185 Stellen; bei Bedarf in Abrechnung und Einstellungen geteilt)
4. **Feld-App:** `field.dart` umstellen (94 Stellen), Kontrastregel 7 : 1 für die Hauptknöpfe, Rendertest für Heute, Woche und Profil, Szenarien aus „Feld-App im dunklen Thema“; danach `migrated` entfernen, alle Budgets 0, `NahbarColors` löschen, `darkThemeReleased = true`.

Die Stellenzahlen sind Schätzungen aus der Zählung oben; ein Slice, der 500 Zeilen überschreitet, wird an einer Dateigrenze geteilt.

## Risiken

- **`const` fällt weg:** `context.colors` ist keine Konstante. Viele `const TextStyle(color: NahbarColors.muted)` werden nicht-konstant. Der Leistungsverlust ist bei diesen Größen vernachlässigbar; die Lint-Regel `prefer_const_constructors` meldet nichts, weil der Ausdruck nicht mehr konstant sein kann.
- **Fehlerhafte Mischfarben:** `withValues(alpha: …)` auf Statusfarben ergibt im dunklen Thema andere Mischungen. Der Rendertest misst die gemischte Fläche; auffällige Stellen bekommen eine eigene Rolle.
- **Halbfertiger Zustand:** zwischen Slice 2 und 4 sieht niemand im Produkt das dunkle Thema. Wer früher prüfen will, baut lokal mit `darkThemeReleased = true`; eine frühere Freigabe nur für Administratoren wäre möglich, ist aber nicht vorgesehen.

## Datenschutz und Aufbewahrung

Die Darstellung ist keine personenbezogene Fachangabe und verlässt das Gerät nicht. Keine Standort- oder Rechnungsdaten sind betroffen.

## Deployment

Keine Änderung am Hive-Compose-Stack, keine Migration, keine neue Umgebungsvariable. Jeder Slice ändert nur den Web-Build der App und wird mit dem üblichen Deploy des Orchestrators ausgeliefert.

## Abhängigkeiten

- `komponentenkatalog` (PR #658): Das `MaterialThemeAddon` erhält „Dunkel“ (`buildNahbarTheme(Brightness.dark)`), und der Rendertest des Katalogs läuft je Anwendungsfall in beiden Themen. Diese Aufgabe gehört in den PR, der als zweiter von beiden landet.
- `auslastungsplanung`: Ampelfarben der Planungstafel nutzen die Rollen `green`, `amber`, `rose`; baut die Tafel vor Slice 1, stellt Slice 3c sie mit um.
