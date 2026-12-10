# leistungsnachweis-vordruck Specification

## Purpose

Der Leistungsnachweis sieht aus, wie Matthias und die Pflegekassen ihn kennen: ein Monatsblatt mit einer Spalte je Tag, und dahinter die Einsätze mit Unterschrift.

## Requirements

### Requirement: Monatsblatt mit Tagesraster

Jeder Leistungsnachweis, je Kunde und Monat wie je Rechnung, SHALL mit einem Monatsblatt beginnen. Das Raster MUST eine Spalte je Kalendertag des Zeitraums und eine Summenspalte haben. Die Zeilen MUST in dieser Reihenfolge stehen: „Anfahrt“ mit der Zahl der berechneten Anfahrtspauschalen, sofern im Zeitraum eine berechnet wird; je erbrachter Leistung eine Zeile mit den tatsächlichen Minuten; „Uhrzeit Beginn“; „Uhrzeit Ende“; „Handzeichen“ mit dem Kürzel der Betreuungskraft. Tage ohne Einsatz MUST leer bleiben. Ein Ausfall MUST in der Leistungszeile als „Ausfall“ stehen.

#### Scenario: Monatsblatt für März

- **WHEN** Frau Meier im März 2026 am 3., 10. und 17. je einen Einsatz „Unterstützung im Alltag“ von 09:00 bis 10:30 bei Petra Sommer hatte und Nicole den Leistungsnachweis für März abruft
- **THEN** zeigt das Monatsblatt 31 Tagesspalten, in den Spalten 3, 10 und 17 „90“, „09:00“, „10:30“ und „PS“, alle anderen Tage leer, und in der Summenspalte „270“ Minuten

#### Scenario: Anfahrt im Raster

- **WHEN** „Unterstützung im Alltag“ die Anfahrtspauschale als Zusatzleistung nennt und Frau Meier im März drei Einsätze hatte
- **THEN** steht in der Zeile „Anfahrt“ an den drei Tagen „1“ und in der Summenspalte „3“

#### Scenario: Ohne Anfahrtspauschale

- **WHEN** keine Leistung im März eine Anfahrtspauschale auslöst
- **THEN** hat das Raster keine Zeile „Anfahrt“

### Requirement: Mehrere Einsätze an einem Tag

Hat eine Kundin an einem Tag mehrere Einsätze, SHALL die Zelle des Tages jeden Einsatz in zeitlicher Reihenfolge untereinander zeigen: Minuten, Beginn, Ende und Handzeichen je Einsatz in derselben Reihenfolge. Die Summenspalte MUST alle Einsätze zählen. Bei einer Doppelbesetzung MUST das Handzeichen beide Kürzel nennen und die Minutenzeile die Minuten beider Kräfte wie in der Rechnung.

#### Scenario: Zwei Einsätze an einem Tag

- **WHEN** Frau Meier am 12. März um 09:00–10:00 bei Petra Sommer und um 15:00–16:30 bei Nina Berg betreut wurde
- **THEN** zeigt die Spalte 12 untereinander „60“ und „90“, „09:00“ und „15:00“, „10:00“ und „16:30“, „PS“ und „NB“

#### Scenario: Doppelbesetzung im Raster

- **WHEN** Petra Sommer und Nina Berg am 19. März gemeinsam 09:00–10:00 bei Frau Meier waren
- **THEN** zeigt die Spalte 19 „120“ Minuten und das Handzeichen „PS/NB“

### Requirement: Summen passend zur Rechnung

Unter dem Raster SHALL das Monatsblatt die Zahl der Einsätze, die tatsächlichen Stunden und die abgerechneten Stunden nach angefangener Viertelstunde je Einsatz zeigen. Beim Leistungsnachweis einer Rechnung MUST die Zahl der Anfahrtspauschalen und die abgerechneten Stunden je Leistung den Positionen der Rechnung entsprechen.

#### Scenario: Abgerechnete Stunden

- **WHEN** Frau Meier im März einen Einsatz von 10:02 bis 10:40 hatte und Nicole den Leistungsnachweis zur Märzrechnung abruft
- **THEN** zeigt das Raster „38“ Minuten, und unter dem Raster steht „abgerechnet: 0:45 Std.“, wie auf der Rechnung

### Requirement: Kostenträger mit Vertragsart

Der Kopf des Monatsblatts SHALL die Einrichtung mit Name, Anschrift und IK-Nummer, die versicherte Person mit Name, Geburtsdatum, Versichertennummer und Pflegegrad, den Zeitraum und den Kostenträger mit Vertragsart zeigen. Die Vertragsart MUST sich aus den Leistungen des Zeitraums ergeben: Verhinderungspflege als „Verhinderungspflege § 39 SGB XI“, alle anderen Leistungen als „§ 45b SGB XI“; bei beiden MUST beide genannt werden. Hat die Kundin eine Pflegekasse als Kostenträger, MUST diese genannt werden, auch wenn privat abgerechnet wird. Der Text „Selbstzahler“ MUST nur bei einer Kundin ohne Pflegekasse und ohne Versichertennummer stehen.

#### Scenario: Vertragsart nach § 45b

- **WHEN** Frau Meier bei der Pflegekasse „AOK Musterland“ versichert ist und im März nur „Unterstützung im Alltag“ bekam
- **THEN** steht im Kopf „Kostenträger: AOK Musterland – § 45b SGB XI“ und ihre Versichertennummer

#### Scenario: Kein Selbstzahler bei Versicherten

- **WHEN** Frau Meier eine Versichertennummer und die Pflegekasse „AOK Musterland“ hat, ihr März aber privat abgerechnet wird
- **THEN** steht im Kopf „AOK Musterland – § 45b SGB XI“ und nirgends „Selbstzahler“

#### Scenario: Verhinderungspflege im selben Monat

- **WHEN** Frau Meier im März Leistungen nach § 45b und eine Verhinderungspflege bekam
- **THEN** nennt der Kopf „§ 45b SGB XI, Verhinderungspflege § 39 SGB XI“, und das Raster hat für jede Leistung eine eigene Zeile

### Requirement: Einsatzliste mit Unterschriften

Nach dem Monatsblatt SHALL derselbe Leistungsnachweis die Einsatzliste mit Datum, Beginn, Ende, Dauer, Leistung, Mitarbeitenden und der Unterschrift der Kundin je Einsatz enthalten, wie bisher. Darunter MUST die Bestätigung mit Unterschriftszeilen für die versicherte Person und die Einrichtung stehen. Ist der Monat per Monatsunterschrift oder Papiervermerk freigegeben, MUST das Monatsblatt das mit Datum vermerken.

#### Scenario: Einsätze einzeln unterschrieben

- **WHEN** Frau Meier alle drei Einsätze im März in der App unterschrieben hat
- **THEN** zeigt der zweite Teil des Nachweises die drei Einsätze mit ihren Unterschriften, und das Monatsblatt vermerkt „Alle Einsätze unterschrieben“

#### Scenario: Monatsunterschrift vermerkt

- **WHEN** Frau Meier den Leistungsnachweis für März am 1. April in der App unterschrieben hat
- **THEN** vermerkt das Monatsblatt „Monatsunterschrift vom 01.04.2026“
