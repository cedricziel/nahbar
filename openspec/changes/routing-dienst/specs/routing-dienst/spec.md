# Spec Delta

## Purpose

Fahrtstrecken auf der Straße im eigenen Netz berechnen und Lücken der Karte oder Ausfälle erkennbar machen.

## ADDED Requirements

### Requirement: Routing im eigenen Netz

Das System SHALL Fahrtstrecken mit einem selbst betriebenen Dienst berechnen. Maßgeblich MUST die schnellste Route mit dem Auto sein. Koordinaten MUST NOT an einen öffentlichen Routing-Dienst gehen.

#### Scenario: Schnellste Route zählt

- **WHEN** der Dienst für eine Fahrt die schnellste Route mit 7,4 km liefert
- **THEN** speichert das System 7,4 km mit der Herkunft „Routing“

### Requirement: Punkte außerhalb der Karte

Das System MUST eine Route verwerfen, wenn der Dienst Start oder Ziel mehr als 1 km versetzt, weil die Karte dort keine Straße kennt.

#### Scenario: Ziel jenseits der Landesgrenze

- **WHEN** das Ziel außerhalb der geladenen Karte liegt und der Dienst eine Route bis zum Kartenrand liefert
- **THEN** speichert das System die gekennzeichnete Schätzung statt der zu kurzen Route und protokolliert den Grund ohne Koordinaten

### Requirement: Ausfall und Aufbereitung blockieren nicht

Die API MUST ohne Routing-Dienst starten und arbeiten. Aufbereitung und Erneuerung der Karte MUST getrennt von der API laufen; eine gescheiterte Erneuerung MUST die bisherige Karte erhalten.

#### Scenario: Routing-Dienst nicht erreichbar

- **WHEN** der Dienst während eines Check-outs nicht antwortet
- **THEN** gelingt der Check-out, und die Fahrt trägt die gekennzeichnete Schätzung

#### Scenario: Erneuerung scheitert

- **WHEN** das Laden einer neuen Karte abbricht
- **THEN** rechnet der Dienst mit der bisherigen Karte weiter
