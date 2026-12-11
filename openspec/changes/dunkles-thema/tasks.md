# Tasks

Jede Slice ist ein eigener PR unter etwa 500 Zeilen. Tests werden zuerst rot geschrieben und laufen in CI. Story-Tests (`**Story:**`) gibt es nicht, weil keine Board-Story das dunkle Thema verlangt; `make score` bleibt unverändert. Jeder Slice prüft `flutter analyze --no-fatal-infos`, `flutter test` in `apps/app` und `openspec validate --all`.

Abhängigkeiten:

- `komponentenkatalog` (PR #658): Das Thema-Addon des Katalogs bekommt „Dunkel“, sobald diese Änderung Slice 1 und der Katalog Slice 1 gebaut haben (Task 5.1).
- `auslastungsplanung`: Die Ampelfarben der Planungstafel nutzen die Rollen `green`, `amber` und `rose`. Ist die Tafel vor Slice 3c auf `main`, stellt 3c sie mit um; sonst baut sie direkt auf den Rollen.

## 1. Farbrollen und dunkles Thema

- [x] 1.1 `NahbarPalette` als `ThemeExtension` mit allen Rollen aus `design.md`, Instanzen `light` und `dark`, `context.colors`; `buildNahbarTheme(Brightness)` setzt `ColorScheme`, Eingabefelder, Knöpfe und Snackbar aus der Palette statt aus `Colors.white`; Verifikation: Widget-Test baut beide Themen und findet die Erweiterung mit den Startwerten aus `design.md`
- [x] 1.2 `test/theme_contrast_test.dart` mit WCAG-2.1-Rechnung; die drei Korrekturen im hellen Thema (`amber` `#A14A06`, `green` `#137238`, `muted` `#5F6C66`); Verifikation: Szenarien „Warnung auf weichem Grund im hellen Thema“, „Gedämpfter Text im dunklen Thema“ und „Zu schwache neue Farbe“ (lokale Probe mit 3,8 : 1, nicht committet) verhalten sich wie beschrieben
- [ ] 1.3 `AppText` ohne feste Farben (`navGroup` ist erledigt; `small` und `label` behalten `muted` bis zu 4.3, weil sie an 395 Stellen stehen: jeder Slice stellt seine Dateien auf `context.smallText` und `context.labelText` um, 4.3 löscht die festen Stile); Verifikation: bestehende Widget-Tests bleiben grün, `grep -n NahbarColors lib/theme.dart` zeigt keine Verwendung in `AppText`
- [x] 1.4 Lint-Regeln `static colour tokens` (682) und `material colour constants` (104) in `test/design_system_lint_test.dart`, `colour literals` (12) verweist auf `context.colors`; Skill `ui-components` nennt die Farbrollen; Verifikation: Szenario „Neue feste Farbe“ als lokale Probe (nicht committet) scheitert, der echte Stand besteht
- [x] 1.5 `darkThemeReleased = false`; `MaterialApp` bekommt `darkTheme`, erzwingt aber `ThemeMode.light`; Verifikation: Widget-Test mit Plattformhelligkeit dunkel zeigt weiterhin das helle Thema

## 2. Wahl der Darstellung

- [x] 2.1 `AppState.appearance` mit Speicherung unter `appearance.<userId>` in `SharedPreferences`, Rückfall auf `system` beim Abmelden und bei unbekanntem Wert; Verifikation: Unit-Tests für „Wahl bleibt nach dem Abmelden“, „Anmeldeseite folgt dem System“ und „Geteiltes Tablet“
- [x] 2.2 `AppearanceSwitch` in `widgets.dart` (System, Hell, Dunkel) mit Eintrag im Inventar des Skills; eingebaut im Kontomenü der Shell (breit und schmal), im Profil der Feld-App und im Menü der Betreuungsansicht; sichtbar nur bei `darkThemeReleased`; Verifikation: Widget-Tests „Wahl wirkt sofort“ (Filter und Scrollposition bleiben) und „Darstellung im Profil“ mit Freigabe über Testparameter
- [x] 2.3 `themeMode` folgt `appState.appearance`, wenn freigegeben; Verifikation: Widget-Tests „Voreinstellung folgt dem System“ und „Systemwechsel bei offener App“ (Plattformhelligkeit im Test umschalten, laufender Check-in bleibt)
- [x] 2.4 Kein Modus an die API; Verifikation: Test mit Mock-Client zeichnet alle Anfragen nach einem Wechsel auf und findet keinen Darstellungswert (Szenario „Anderes Gerät“)

## 3. Umstellung der festen Farben

Jeder Slice ersetzt die festen Farben seiner Dateien durch `context.colors`, senkt die drei Budgets auf die neue Zählung und nimmt seine Bildschirme in die Liste `migrated` von `test/dark_theme_screens_test.dart` auf. Der Rendertest kommt mit 3a.

- [x] 3a Gemeinsame Komponenten (`widgets.dart`, `nahbar_table.dart`, `filter_bar.dart`, `date_time_fields.dart`, `search_select.dart`, `series_rhythm_fields.dart`, `day_timeline.dart`, `day_review_table.dart`, `year_planner.dart`, `budget_account_view.dart`, `budget_adjustments.dart`, `invoice_payments.dart`, `voice_memo_player.dart`, `app_update.dart`, `palette/palette_panel.dart`); dazu `test/dark_theme_screens_test.dart` mit 320 × 640 und 1280 × 800, Überlaufprüfung und Kontrast ≥ 3 : 1 je Text; Verifikation: Szenario „Weißer Text auf weißer Karte“ als lokale Probe scheitert, Budgets gesenkt, Szenarien „Statuschip in beiden Themen“ als Widget-Test
- [x] 3b Rahmen und Sitzung (`shell.dart`, `login.dart`, `password.dart`, `client_home.dart`, `signature_dialog.dart` mit `SignaturePalette`, `travel_signature.dart`, `sync_conflicts.dart`, `global_search.dart`, `notices.dart`); Verifikation: Rendertest für Anmeldung und Betreuungsansicht in `migrated`, Szenarien „Seitenleiste bleibt dunkel“ und „Unterschrift im dunklen Thema“ (Strichfarbe der gespeicherten PNG ist dunkel) als Widget-Tests
- [x] 3c Planung (`schedule.dart`, `termine.dart`, `two_weeks.dart`, `open_demand.dart`, `care_demand_plan.dart`, `care_demand_dialog.dart`, `day_review.dart`, `vacation.dart`, `utilization.dart`, Planungstafel falls vorhanden); bei mehr als 500 Zeilen `schedule.dart` als eigener PR; Verifikation: Rendertest für Termine, Dienstplan und Auslastung, Szenarien „Diagramm folgt dem Thema“ und „Ampel ohne Farbsehen“
- [x] 3d Stammdaten (`dashboard.dart`, `clients.dart`, `client_*.dart`, `employees.dart`, `employee_*.dart`, `personal_data.dart`, `budgets.dart`, `history.dart`, `users.dart`, `roles.dart`, `modules.dart`, `import_wizard.dart`, `access_log.dart`, `change_log.dart`, `form_dialog.dart`); Verifikation: Rendertest für Dashboard, Kundenliste, Kundendetail und Mitarbeitende, Szenarien „Kundenliste im dunklen Thema“ und „Dashboard schmal und dunkel“
- [x] 3e Abrechnung und Einstellungen (`invoices.dart`, `invoice_*.dart`, `billing_*.dart`, `dunning*.dart`, `travel.dart`, `trip_correction.dart`, `mileage_rate.dart`, `month_release.dart`, `proofs.dart`, `visit_*.dart`, `work_day_card.dart`, `datev_settings.dart`, `webhooks.dart`, `settings.dart`, `tenant_profile.dart`, `assistant.dart`); bei mehr als 500 Zeilen in Abrechnung und Einstellungen teilen; Verifikation: Rendertest für Rechnungen, Mahnwesen und Einstellungen, Szenarien „Rechnung aus dem dunklen Thema“ (Anfrage für das PDF ist in beiden Themen gleich) und „CSV-Export“

## 4. Feld-App und Freigabe

- [ ] 4.1 `field.dart` umstellen (94 Stellen); Hauptknöpfe mit `onAccent` auf `teal`; Rahmen der Desktop-Ansicht mit `fieldFrame`; Verifikation: Kontrasttest prüft `onAccent` auf `teal` im dunklen Thema ≥ 7 : 1, Rendertest für Heute, Woche und Profil bei 320 × 640
- [ ] 4.2 Szenarien „Check-in abends“ und „Offline im dunklen Thema“ als Widget-Tests; Verifikation: beide grün
- [ ] 4.3 Liste `migrated` entfernen, alle drei Budgets 0, `NahbarColors` aus `theme.dart` löschen, `darkThemeReleased = true`; Verifikation: Lint-Test und Rendertest über alle Kernbildschirme grün
- [ ] 4.4 Manuelle Prüfung auf einem Telefon im Freien bei Tageslicht und abends, in beiden Themen: Heute, Einsatz starten, Unterschrift, Einsatz beenden, offline auschecken; Verifikation: Befund mit Gerät, Uhrzeit und Auffälligkeiten im PR
- [ ] 4.5 Nach dem Deploy durch den Orchestrator URL melden; Verifikation: die Web-App auf Hive zeigt im Kontomenü „Darstellung“, „Dunkel“ färbt Dashboard und Feld-App dunkel, die Rechnung als PDF bleibt hell

## 5. Komponentenkatalog

- [ ] 5.1 Sobald `apps/widgetbook` existiert: „Dunkel“ im Thema-Addon aus `buildNahbarTheme(Brightness.dark)`, Rendertest des Katalogs in beiden Themen; Verifikation: Widget-Test findet „Hell“ und „Dunkel“ im Addon, der Rendertest läuft je Anwendungsfall in beiden Themen, `https://cedricziel.github.io/nahbar/widgetbook/` zeigt „Dunkel“
