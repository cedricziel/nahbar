# Design

## Kontext

Die Einträge der Büro-Navigation stehen als Liste `NavEntry` in `apps/app/lib/screens/shell.dart`; die Reihenfolge der Liste ist die Reihenfolge im Menü, `group` ordnet die Gruppe zu, und `navSections` bildet daraus die Abschnitte.

## Entscheidungen

- **Nur Reihenfolge und Gruppe.** Der Eintrag `/travel` wandert in der Liste hinter `/month-release` und bekommt `group: NavGroup.abrechnung`. Weitere Codeänderungen sind nicht nötig; die Trennlinien der schmalen Seitenleiste folgen den Gruppen.
- **Sichtbarkeit.** `rollenbasierte-navigation` bleibt maßgeblich. Die Teamleitung sieht „Fahrtkosten“ wie bisher; die Gruppe „Abrechnung“ ist für sie damit nicht mehr nur Prüfung und Freigabe von Einsätzen, sondern auch von Fahrten.
- **Modul.** „Fahrtkosten“ hängt am Modul „fahrtkosten“ (`apps/app/lib/access.dart:45`), nicht an „abrechnung“, und bleibt sichtbar, wenn „abrechnung“ abgeschaltet ist.
- **Datenmodell, API, Migration.** Keine. Die Migrationsnummern 077–079 werden hier nicht gebraucht.
- **Befehlspalette.** Sie listet Seiten nach der Navigation; „Fahrtkosten“ erscheint dort unter „Abrechnung“, ohne eigene Änderung.

## Deployment

Nur ein neuer Web-Build; keine Migration, keine Umgebungsvariable, der Hive-Compose-Stack bleibt unverändert.

## Datenschutz und Aufbewahrung

Keine Auswirkung; Standort- und Rechnungsdaten sind nicht betroffen.

## Tests

- Journey-Test: `fahrtkosten bei der Freigabe` in `apps/app/integration_test/rollenbasierte_navigation_test.dart` (Büro und Teamleitung öffnen das Menü, „Fahrtkosten“ steht nach „Monatsfreigabe“, Tipp öffnet `/travel`).
- Pending-Story-Test: `apps/app/integration_test/fahrtkosten_navigation_test.dart`.
