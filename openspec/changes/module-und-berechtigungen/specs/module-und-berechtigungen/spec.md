# Spec Delta

## Purpose

Funktionen als Module je Mandant ein- und ausschalten und Zugriffe über Berechtigungen und frei kombinierbare Rollen statt fester Rollennamen steuern.

## ADDED Requirements

### Requirement: Modulkatalog

Das System SHALL seine Funktionen in Module gliedern. Jedes Modul MUST einen Schlüssel, einen Namen, seine vorausgesetzten Module und seine Berechtigungen haben. Das Modul `kern` MUST immer aktiv sein. Das System SHALL den Katalog über die API abrufbar machen.

#### Scenario: Katalog abrufen

- **WHEN** ein angemeldeter Benutzer den Modulkatalog abruft
- **THEN** erhält er alle Module mit Namen, Voraussetzungen und dem Hinweis, ob sie bei seinem Mandanten aktiv sind

### Requirement: Module je Mandant schalten

Das System SHALL Benutzern mit der Berechtigung `module.verwalten` erlauben, Module ihres Mandanten ein- und auszuschalten. Das System MUST das Ausschalten ablehnen, solange ein aktives Modul es voraussetzt, und das Einschalten ablehnen, solange eine Voraussetzung ausgeschaltet ist. Ein Modul MUST nur aktiv sein, wenn es nicht ausgeschaltet ist und alle seine Voraussetzungen aktiv sind. Ausschalten MUST keine Daten löschen; Aufbewahrungsfristen und Löschungen nach Betroffenenrechten MUST weiterlaufen. Neue Module MUST für bestehende Mandanten aktiv sein, sofern ihre Voraussetzungen aktiv sind.

#### Scenario: Mahnwesen ausschalten

- **WHEN** das Büro das Modul `mahnwesen` ausschaltet
- **THEN** antworten alle Mahnwesen-Routen mit 404, die Mahnwesen-Werkzeuge fehlen im Assistenten und in der MCP-Schnittstelle, und das Menü zeigt kein Mahnwesen

#### Scenario: Voraussetzung abschalten

- **WHEN** das Büro `abrechnung` ausschalten will, während `mahnwesen` aktiv ist
- **THEN** lehnt das System mit einem Konflikt ab und nennt `mahnwesen`

#### Scenario: Wieder einschalten

- **WHEN** das Büro ein zuvor ausgeschaltetes Modul wieder einschaltet
- **THEN** sind dessen frühere Daten sichtbar, soweit Aufbewahrungsfristen oder Löschungen sie nicht inzwischen entfernt haben

#### Scenario: Neues Modul mit ausgeschalteter Voraussetzung

- **WHEN** eine neue Version ein Modul ergänzt, dessen Voraussetzung bei einem Mandanten ausgeschaltet ist
- **THEN** ist das neue Modul bei diesem Mandanten aus, bis die Voraussetzung wieder eingeschaltet wird

#### Scenario: Kern ausschalten

- **WHEN** jemand das Modul `kern` ausschalten will
- **THEN** lehnt das System die Anfrage ab

### Requirement: Berechtigungen mit Reichweite

Das System MUST jeden geschützten Zugriff über eine Berechtigung des Katalogs prüfen statt über einen Rollennamen. Datenbezogene Berechtigungen MUST eine Reichweite haben: `alle` für den ganzen Mandanten, `team` für Mitarbeitende der geleiteten Teams, deren Klienten und die eigenen Datensätze, `eigene` für die mit dem Zugang verknüpfte Person. Fehlt die Berechtigung, MUST das System mit 403 antworten; liegt ein Datensatz außerhalb der Reichweite, MUST es ihn wie nicht vorhanden behandeln. Gehört die Route zu einem ausgeschalteten Modul, MUST das System mit 404 antworten, bevor es Berechtigungen prüft.

#### Scenario: Reichweite eigene

- **WHEN** ein Zugang mit `einsaetze.lesen:eigene` die Einsatzliste abruft
- **THEN** enthält sie nur veröffentlichte Einsätze der verknüpften Person

#### Scenario: Reichweite team

- **WHEN** ein Zugang mit `einsaetze.lesen:team` einen Einsatz einer anderen Mitarbeiterin außerhalb seiner Teams abruft
- **THEN** antwortet das System mit 404

#### Scenario: Berechtigung fehlt

- **WHEN** ein Zugang ohne `rechnungen.ausstellen` eine Rechnung ausstellen will
- **THEN** antwortet das System mit 403 und ändert nichts

### Requirement: Systemrollen

Das System SHALL je Mandant die Systemrollen `betreuungskraft` (Mitarbeiter), `teamleitung`, `verwaltung`, `geschaeftsfuehrung`, `buero` (Anzeigename „Admin“), `pdl` und `kunde` bereitstellen. Die Berechtigungen von `buero`, `pdl`, `teamleitung`, `betreuungskraft` und `kunde` MUST dem Zugriff der bisherigen Rollen `office`, `pdl`, `teamlead`, `field` und `client` entsprechen. Ausnahmen: `pdl` darf nach der Regel „Keine Rechteausweitung“ künftig die Rolle `pdl` vergeben und Zugänge mit `pdl` verwalten; `teamleitung` darf Zugänge der Mitarbeitenden ihrer Teams verwalten (Berechtigung `zugaenge.verwalten`, begrenzt durch dieselbe Regel). `teamleitung` liest Dienstplan, Einsätze, Abwesenheiten und Übersicht aller Teams (`dienstplan.lesen`, `einsaetze.lesen`, `abwesenheiten.lesen`, `uebersicht.lesen` mit Reichweite `alle`), ändert aber weiterhin nur das eigene Team. Der Schlüssel `buero` bleibt aus Kompatibilitätsgründen erhalten, bestehende Zugänge behalten ihn und damit ihren vollen Zugriff.

`buero` MUST alle Berechtigungen des Katalogs haben. `geschaeftsfuehrung` MUST alle Berechtigungen von `verwaltung` und zusätzlich `mandant.verwalten`, `kilometersaetze.festlegen`, `buchhaltung.einstellen`, `mahnwesen.einstellen`, `datenschutz.verwalten` und `kundenpreise.festlegen` (abweichende Zusatzleistungspreise je Kunde) haben. `verwaltung` MUST alle Berechtigungen des Katalogs außer diesen und außer `module.verwalten`, `rollen.verwalten`, `webhooks.verwalten` und `chatnachrichten.loeschen` haben. Damit hat `geschaeftsfuehrung` mehr Rechte als `verwaltung`, und `buero` hat alle. Systemrollen MUST NOT bearbeitet oder gelöscht werden können.

Die Berechtigungen für Löhne und Personalangaben MUST so verteilt sein: `verguetung.lesen` hat die Reichweiten `alle` und `team`; `pdl` hat sie mit `alle`, `teamleitung` mit `team`, `betreuungskraft` und `kunde` haben sie nicht. `personalakte.lesen` haben neben `buero`, `geschaeftsfuehrung` und `verwaltung` auch `pdl`. `verguetung.bearbeiten`, `personalakte.bearbeiten` und `personalbogen.exportieren` (Personalbögen als PDF oder CSV exportieren) haben ohne Reichweite nur `buero`, `geschaeftsfuehrung` und `verwaltung`.

Die Berechtigungen für den Chat (Change `chat`) MUST so verteilt sein: `chat.nutzen` haben alle Systemrollen außer `kunde`; `chatraeume.verwalten` haben `buero`, `geschaeftsfuehrung`, `verwaltung`, `pdl` und `teamleitung`; `chatnachrichten.loeschen` haben nur `buero`, `geschaeftsfuehrung` und `pdl`.

#### Scenario: Migration bestehender Zugänge

- **WHEN** die Migration einen Zugang mit bisheriger Rolle `teamlead` überträgt
- **THEN** hat der Zugang die Rolle `teamleitung` und erreicht dieselben Routen und Daten wie zuvor

#### Scenario: Systemrollen stehen bereit

- **Story:** S20 AK1
- **WHEN** Matthias als Admin die Rollenliste abruft
- **THEN** enthält sie die Systemrollen Mitarbeiter (`betreuungskraft`), Teamleitung, Verwaltung, Geschäftsführung und Admin (`buero`), alle als Systemrolle gekennzeichnet

#### Scenario: Geschäftsführung hat mehr Rechte als Verwaltung

- **Story:** S20 AK3
- **WHEN** je ein Zugang mit der Rolle `verwaltung`, `geschaeftsfuehrung` und `buero` die Stammdaten des Trägers ändern will
- **THEN** antwortet das System für `verwaltung` mit 403 und für `geschaeftsfuehrung` und `buero` mit Erfolg

#### Scenario: Admin darf alles

- **Story:** S20 AK3
- **WHEN** ein Zugang mit der Rolle `buero` Module schaltet, Rollen anlegt und Webhooks verwaltet
- **THEN** führt das System jede Aktion aus, während `geschaeftsfuehrung` und `verwaltung` dafür 403 erhalten

#### Scenario: Systemrolle ändern

- **WHEN** jemand die Berechtigungen der Rolle `pdl` ändern will
- **THEN** lehnt das System die Anfrage ab

### Requirement: Eigene Rollen

Das System SHALL Benutzern mit `rollen.verwalten` erlauben, eigene Rollen anzulegen, umzubenennen, deren Berechtigungen zu ändern und sie zu löschen. Eine Rolle MUST die Art `personal` oder `kunde` haben. Das System MUST nur Berechtigungen und Reichweiten des Katalogs annehmen. Eine Rolle, die noch Zugängen zugeordnet ist, MUST NOT gelöscht werden. Änderungen an einer Rolle MUST bei der nächsten Anfrage aller Zugänge mit dieser Rolle wirken.

#### Scenario: Rolle Abrechnungskraft

- **WHEN** das Büro eine Rolle mit `rechnungen.lesen:alle` und `rechnungen.ausstellen` anlegt und einem Zugang zuordnet
- **THEN** kann dieser Zugang Rechnungen sehen und ausstellen, aber nicht den Dienstplan bearbeiten

#### Scenario: Unbekannte Berechtigung

- **WHEN** eine Rolle mit einer Berechtigung angelegt werden soll, die der Katalog nicht kennt
- **THEN** lehnt das System die Anfrage ab

#### Scenario: Zugeordnete Rolle löschen

- **WHEN** eine eigene Rolle gelöscht werden soll, die noch einem Zugang zugeordnet ist
- **THEN** lehnt das System mit einem Konflikt ab

### Requirement: Mehrere Rollen je Zugang

Das System SHALL einem Zugang eine oder mehrere Rollen zuordnen. Die effektiven Rechte MUST die Vereinigung aller Rollen sein; je Berechtigung MUST die weiteste Reichweite gelten (`alle` vor `team` vor `eigene`). Alle Rollen eines Zugangs MUST zur Art des Zugangs passen: Zugänge, die mit einer Kundin oder einem Kunden verknüpft sind, erhalten nur Rollen der Art `kunde`; alle anderen Zugänge, auch bestehende ohne Verknüpfung, erhalten nur Rollen der Art `personal`. Für Zugänge ohne Verknüpfung MUST die Reichweite `eigene` keine Datensätze umfassen. Eine Änderung der Rollen MUST bestehende Sitzungen des Zugangs beenden.

#### Scenario: Teamleitung fährt selbst Einsätze

- **Story:** S20 AK2
- **WHEN** ein Zugang die Rollen `teamleitung` und `betreuungskraft` hat
- **THEN** sieht er den Dienstplan seiner Teams und kann eigene Einsätze ein- und auschecken

#### Scenario: Arten mischen

- **WHEN** einem mit einer Mitarbeiterin verknüpften Zugang zusätzlich die Rolle `kunde` zugeordnet werden soll
- **THEN** lehnt das System die Anfrage ab

#### Scenario: Weiteste Reichweite

- **WHEN** ein Zugang eine Rolle mit `einsaetze.lesen:eigene` und eine mit `einsaetze.lesen:team` hat
- **THEN** sieht er die Einsätze seiner Teams und seine eigenen Einsätze, auch solche außerhalb seiner Teams

#### Scenario: Bestehender Zugang ohne Verknüpfung

- **WHEN** die Migration einen Büro-Zugang ohne verknüpfte Mitarbeiterin überträgt
- **THEN** hat er die Rolle `buero` und denselben Zugriff wie zuvor

### Requirement: Keine Rechteausweitung

Das System MUST verhindern, dass jemand mehr Rechte weitergibt, als er selbst besitzt. Ein Zugang MUST einen anderen Zugang nur verwalten, eine Rolle nur vergeben und eine eigene Rolle nur anlegen, ändern oder löschen, wenn die damit erreichbaren Datensätze vor und nach der Änderung in seinen eigenen enthalten sind. Bei der Reichweite `team` MUST das System die tatsächlich geleiteten Teams und die eigenen Datensätze des verwalteten Zugangs vergleichen, nicht nur die Bezeichnung der Reichweite. Niemand darf die eigenen Rollen ändern, den eigenen Zugang sperren oder für sich selbst einen Reset-Link erzeugen. Mindestens ein aktiver Zugang des Mandanten MUST die Rolle `buero` behalten.

#### Scenario: PDL vergibt Büro

- **WHEN** ein Zugang mit der Rolle `pdl` einem anderen Zugang die Rolle `buero` geben will
- **THEN** antwortet das System mit 403 und ändert nichts

#### Scenario: Rolle über eigene Rechte hinaus

- **WHEN** ein Zugang mit `rollen.verwalten`, aber ohne `mandant.verwalten`, eine Rolle mit `mandant.verwalten` anlegen will
- **THEN** antwortet das System mit 403

#### Scenario: Andere Teams

- **WHEN** ein Zugang mit Team-Reichweite einen Zugang verwalten oder zurücksetzen will, der ein Team leitet, das er selbst nicht leitet
- **THEN** antwortet das System mit 403

#### Scenario: Letztes Büro

- **WHEN** dem einzigen aktiven Zugang mit `buero` diese Rolle entzogen oder der Zugang gesperrt werden soll
- **THEN** lehnt das System mit einem Konflikt ab

### Requirement: Rechte und Module der Sitzung

Das System SHALL nach der Anmeldung und über `/me` die Rollen, die effektiven Berechtigungen und die aktiven Module des Zugangs liefern. Die App MUST Menüeinträge und Seiten nur anzeigen, wenn das Modul aktiv ist und die Berechtigung vorliegt, und Direktlinks auf andere Seiten zur Startseite des Zugangs umleiten. API-Schlüssel MUST die Rechte ihres Zugangs haben.

#### Scenario: Menü nach Rechten

- **WHEN** ein Zugang mit einer eigenen Rolle ohne Rechnungsberechtigungen sich anmeldet
- **THEN** zeigt die App weder „Rechnungen“ noch „Mahnwesen“, und ein Direktlink auf `/invoices` führt zur Startseite

#### Scenario: Werkzeuge nach Rechten

- **WHEN** ein Zugang über die MCP-Schnittstelle die Werkzeugliste abruft
- **THEN** enthält sie nur Werkzeuge aktiver Module, für die der Zugang die Berechtigung hat
