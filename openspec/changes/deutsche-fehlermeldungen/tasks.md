# Tasks

## 1. Backend

- [x] 1.1 Meldungskatalog mit deutscher `message` und `reason` für `409`; `TestUserFacingErrorsHaveGermanMessages` besteht
- [x] 1.2 Fehlender Resturlaub sendet Grund, Tage und deutsche Meldung; `TestInsufficientBalanceNamesTheDays` besteht

## 2. App

- [x] 2.1 `ApiError` zeigt `message` oder einen deutschen Standardtext; `flutter test test/api_test.dart` besteht
- [x] 2.2 Beschriftungen auf „Mitarbeitende“ und „Mitarbeiter:in“ umstellen, Regel in `docs/glossar.md`; `flutter test` besteht

## 3. Auslieferung

- [ ] 3.1 Mit dem Verify-Skill gegen eine Wegwerf-Instanz prüfen; `verify: all checks passed`
- [ ] 3.2 Auf Hive deployen; `https://nahbar.58lab.org` zeigt bei zu wenig Resturlaub die deutsche Meldung
