# Spec Delta

## Purpose

Das Büro rechnet einen ganzen Monat in einem Durchgang ab und erhält je Kostenträger ein druckfertiges Paket.

## ADDED Requirements

### Requirement: Vorschau der Monatsabrechnung

Das System MUST für einen Monat jede Kundin und jeden Kunden auflisten, die abgeschlossene, noch nicht abgerechnete Einsätze mit Ist-Zeiten in diesem Monat haben, gruppiert nach dem Kostenträger, an den die Rechnung ginge, mit Selbstzahlern als eigener Gruppe. Je Kunde MUST die Vorschau Anzahl Einsätze, Betrag und die Hinderungsgründe zeigen, die das Ausstellen auslösen würde; je Gruppe die Summe. Die Vorschau MUST nichts speichern und dieselben Beträge zeigen, die die Einzelerzeugung berechnet.

#### Scenario: Gruppen und Summen

- **GIVEN** im November haben zwei Kunden der AOK und ein Selbstzahler abrechenbare Einsätze
- **WHEN** das Büro die Vorschau für November abruft
- **THEN** enthält sie die Gruppe AOK mit zwei Kunden und deren Summe und die Gruppe Selbstzahler mit einem Kunden

#### Scenario: Hinderungsgründe vorab

- **GIVEN** einem Kunden der AOK fehlt die Versichertennummer und ein Einsatz ist nicht unterschrieben
- **WHEN** das Büro die Vorschau abruft
- **THEN** stehen bei diesem Kunden die Gründe „Versichertennummer fehlt“ und „Einsätze ohne Unterschrift“ und es wurde keine Rechnung angelegt

#### Scenario: Budget und Abtretung

- **GIVEN** ein Kunde überschreitet mit dem Monat sein Budget und seine Abtretungserklärung endet vor dem Monat
- **WHEN** das Büro die Vorschau abruft
- **THEN** stehen bei ihm die Gründe „Budget überschritten“ und „Abtretung deckt den Monat nicht“

### Requirement: Abrechnungslauf

Das System MUST für einen Monat und eine Auswahl von Kunden in einer Aktion je Kunde einen Entwurf mit den Regeln der Einzelerzeugung anlegen und ihn ausstellen, wenn das Ausstellen ohne Bestätigung möglich ist. Jede Kundin MUST für sich vollständig oder gar nicht verarbeitet werden: Scheitert die Erzeugung, bleibt nichts zurück; scheitert das Ausstellen, bleibt genau der Entwurf. Das Ergebnis MUST je Kunde den Ausgang (`issued`, `draft`, `failed`) und bei `draft` und `failed` den deutschen Grund nennen. Der Lauf MUST beide Berechtigungen „Rechnungen erstellen“ und „Rechnungen ausstellen“ verlangen.

#### Scenario: Lauf mit gemischtem Ergebnis

- **GIVEN** drei ausgewählte Kunden, von denen einer keine Versichertennummer hat
- **WHEN** das Büro den Lauf für November startet
- **THEN** sind zwei Rechnungen ausgestellt, der dritte Kunde hat einen Entwurf und das Ergebnis nennt für ihn die fehlende Versichertennummer

#### Scenario: Nichts mehr abzurechnen

- **GIVEN** ein ausgewählter Kunde hat im Monat keine offenen Einsätze mehr
- **WHEN** der Lauf ihn verarbeitet
- **THEN** ist sein Ausgang `failed` mit deutschem Grund und für ihn wurde nichts angelegt

#### Scenario: Ohne Ausstellrecht

- **WHEN** ein Zugang ohne „Rechnungen ausstellen“ den Lauf startet
- **THEN** antwortet das System mit `403` und legt nichts an

### Requirement: Paket je Kostenträger

Das System MUST für einen Monat und einen Kostenträger (oder die Selbstzahler) die ausgestellten und bezahlten Rechnungen des Monats als ein PDF liefern: zuerst ein Deckblatt mit Kostenträger, Monat, Liste der Rechnungen mit Nummer, Kunde und Betrag und der Gesamtsumme, danach je Rechnung das bei Ausstellung festgeschriebene Rechnungs-PDF und den festgeschriebenen Leistungsnachweis und die zuletzt hinterlegte Abtretungserklärung der Kundin, sofern der Zugang Kundendokumente lesen darf. Auf Wunsch MUST dieselben Dokumente als ZIP mit einzelnen Dateien geliefert werden. Ohne passende Rechnungen MUST das System mit `404` und deutscher Meldung antworten.

#### Scenario: PDF-Paket der AOK

- **GIVEN** im November wurden zwei Rechnungen an die AOK ausgestellt und für einen der Kunden ist eine Abtretungserklärung hinterlegt
- **WHEN** das Büro das PDF-Paket der AOK für November lädt
- **THEN** beginnt es mit dem Deckblatt samt beiden Rechnungsnummern und der Summe und enthält danach beide Rechnungen, beide Leistungsnachweise und die eine Abtretungserklärung

#### Scenario: ZIP-Paket

- **WHEN** das Büro dasselbe Paket als ZIP lädt
- **THEN** enthält das ZIP das Deckblatt und je Rechnung Rechnung, Leistungsnachweis und gegebenenfalls Abtretungserklärung als einzelne Dateien

#### Scenario: Entwürfe zählen nicht

- **GIVEN** für einen Kostenträger gibt es im Monat nur Entwürfe
- **WHEN** das Büro sein Paket lädt
- **THEN** antwortet das System mit `404`

### Requirement: Alle unterschriebenen Leistungsnachweise als ein PDF

Die Seite Monatsabrechnung SHALL für einen Monat alle unterschriebenen Leistungsnachweise als ein PDF liefern, über alle Kostenträger und Selbstzahler, alphabetisch nach Kunde und unabhängig davon, ob schon Rechnungen ausgestellt sind. Das PDF MUST nur Leistungsnachweise enthalten. Nachweise ohne digitale Monatsunterschrift MUST fehlen; ihre Zahl MUST die Seite vor dem Herunterladen nennen. Ohne unterschriebenen Nachweis MUST das System mit `404` und deutscher Meldung antworten. Jeder Abruf MUST im Zugriffsprotokoll stehen.

#### Scenario: Sammel-PDF im Abrechnungslauf

- **WHEN** im März zwölf Kunden Einsätze hatten, zehn davon den Monat digital unterschrieben haben und Matthias „Unterschriebene Leistungsnachweise (PDF)“ wählt
- **THEN** enthält ein PDF zehn Leistungsnachweise mit Unterschriften, und die Seite nennt zwei Kunden ohne digitale Unterschrift

#### Scenario: Vor dem Ausstellen der Rechnungen

- **WHEN** für den März noch keine Rechnung ausgestellt ist
- **THEN** liefert das System das PDF trotzdem

### Requirement: Seite Monatsabrechnung

Die App MUST Zugängen mit „Rechnungen erstellen“ eine Seite „Monatsabrechnung“ anbieten, auf der sie einen Monat wählen, die Vorschau je Kostenträger mit Hinderungsgründen sehen, Kunden für den Lauf auswählen, den Lauf starten, das Ergebnis je Kunde lesen und je Kostenträger PDF oder ZIP laden. Lauf und Paket MUST nur angeboten werden, wenn der Zugang die nötigen Berechtigungen hat. Die Seite MUST bei 320 px und 1280 px Breite ohne Überlauf bedienbar sein.

#### Scenario: Schmale Ansicht

- **WHEN** die Seite bei 320 px Breite mit zwei Kostenträgern angezeigt wird
- **THEN** sind Monatswahl, Gruppen, Hinderungsgründe und die Aktionen ohne horizontales Scrollen erreichbar

#### Scenario: Ohne Ausstellrecht

- **WHEN** ein Zugang mit „Rechnungen erstellen“, aber ohne „Rechnungen ausstellen“ die Seite öffnet
- **THEN** sieht er die Vorschau und die Pakete, aber keine Schaltfläche für den Lauf

### Requirement: Freigabe des Monats als Hinderungsgrund

Das System MUST in Vorschau und Lauf bei jeder Kundin, deren Leistungsnachweis für den Monat nicht den Status `gesperrt` hat (Monatsfreigabe durch die Teamleitung, siehe Change `leistungsfreigabe`), den Hinderungsgrund „Leistungen nicht zur Abrechnung freigegeben“ ausweisen. Der Lauf MUST für sie keine Rechnung ausstellen; ein angelegter Entwurf bleibt Entwurf. Der Grund MUST sich nicht bestätigen lassen.

#### Scenario: Monat noch nicht freigegeben

- **Story:** S7 AK2
- **GIVEN** der Leistungsnachweis von Frau Meier für November ist `freigegeben`, aber nicht `gesperrt`
- **WHEN** Matthias die Vorschau für November abruft und den Lauf für Frau Meier startet
- **THEN** steht bei Frau Meier der Grund „Leistungen nicht zur Abrechnung freigegeben“, und der Lauf lässt ihre Rechnung als Entwurf stehen
