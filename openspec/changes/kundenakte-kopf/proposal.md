## Why

Der Auftraggeber hat die Kundenakte skizziert (Planungsboard „Kundenakte – Wireframe v2“ und „Konzept Kundenakte“, 11.12.2026). Die Reiter aus `kundenakte-reiter` gibt es schon. Es fehlen der farbige Kundenkopf, gleich breite Reiter und die Übersicht als Kacheln.

## What Changes

- Der Kundenkopf ist ein farbiges Band über den Reitern: rundes Foto, Name mit Geburtsdatum und Alter, Anschrift und Telefon, Pflegegrad und Kostenträger, rechts der Status im Seniorenservice und die Aktionen. In kleinen Fenstern steht eine kompakte Form.
- Die Reiter teilen sich die Breite; der offene ist farbig hinterlegt. Wird es zu eng, lässt sich die Leiste verschieben.
- Die Übersicht zeigt die Kacheln Bereiche, Budget mit Ampel und Prognose, Fristen und Einsätze.
- Einsatzbedarf und abweichende Preise stehen bei den Stammdaten; die Übersicht zeigt den Bedarf nur an. Der Reiter Kontakte nennt auch den ambulanten Dienst.
- „Einsatz planen“ im Menü schmaler Bildschirme öffnet den Dienstplan. Bisher tat der Eintrag nichts.
- Nur die App ändert sich; die API und die Berechtigungen bleiben.

## Capabilities

### Modified Capabilities

- `kundenakte`: Kundenkopf, Reiterleiste, Kacheln der Übersicht und Zuordnung der Karten zu den Reitern.

## Nicht-Ziele

Die Skizze nennt mehr, als Nahbar heute speichert. Diese Punkte fehlen, weil es dafür noch keine Daten gibt. Leere Reiter, Beispielwerte und Schaltflächen ohne Funktion werden nicht angelegt.

Kopf und obere Leiste:

- Kundennummer (automatisch vergeben)
- Pflegegrad „seit“
- Bereiche ambulant und Tagespflege mit eigenem Status; ein Klick auf den Status öffnet noch nichts
- „+ Interessent anlegen“ und die Status Interessent und Warteliste
- Dokumenteneingang

1 Übersicht:

- offene Anträge
- fällige Aufgaben
- letzte Notizen
- „aktiv seit“ je Bereich

2 Stammdaten:

- Anrede
- Historie des Pflegegrads, Begutachtung, Höherstufung
- Sozialamt mit Aktenzeichen
- Einwilligung zur Schweigepflicht; Datenschutz gibt es nur als Dokument, das Foto nur als Bestätigung beim Hochladen
- Versandweg für Rechnung und Leistungsnachweis; es gibt nur die E-Mail für Rechnungen
- Portal-Freigaben
- Leistungen mit Bereich, Art, Zeitraum und Preis; es gibt Umfang und Rhythmus im Einsatzbedarf
- Budgets je Leistung ankreuzen, Reihenfolge, Rest privat
- Budgetprüfung und Kostenvoranschlag für Interessenten

3 Kontakte:

- Aufgabenkreis, „gültig bis“ und Dokument einer Betreuung oder Vollmacht; es gibt nur „Bevollmächtigt“
- abweichender Rechnungsempfänger
- Reihenfolge der Notfallkontakte
- Apotheke, weitere Ärzte und Dienste; es gibt Hausarzt und ambulanten Dienst

4 Bereiche & Verträge (der Reiter fehlt ganz):

- Grund und Datum eines Status
- Vertragsart, Beginn und Kündigung; es gibt nur das Vertragsende
- SEPA-Mandat und Zahlungsweg

5 Budgets:

- Töpfe Sachleistung, Tagespflege und Sozialamt
- Verbrauch je Bereich; Verbrauch bei fremden Anbietern gibt es nur als Korrektur im Budgetkonto
- Monatsverlauf und Übersicht, was in welchem Monat abgerechnet wurde

6 Dokumente & Anträge (der Reiter heißt weiter „Dokumente“):

- Bereich und Stichworte je Dokument
- Ablaufdatum mit Erinnerung
- Aufbewahrungsfrist mit Löschhinweis je Dokument
- Sichtbarkeit je Dokument
- Unterschriftsstatus
- Ablage in SharePoint
- zentraler Eingang für Fotos und E-Mails
- Erstellen aus Vorlagen
- Anträge und Bescheide mit Status, Fristen und Wiedervorlage
- Abtretungserklärungen je Kasse und Topf; es gibt eine je Kunde

7 Verlauf & Aufgaben (der Reiter heißt weiter „Verlauf“):

- Notizen und Gespräche
- Aufgaben und Wiedervorlagen mit Zuständigkeit und Fälligkeit

Ebenfalls nicht enthalten: neue Endpunkte, Felder oder Berechtigungen und die mobile Ansicht in der Feld-App.

## Berechtigungen: Abweichungen von der Skizze

Dieser Change ändert keine Rechte. Heute weicht Nahbar so von „Rollen & Sichtbarkeit“ ab:

- Rechte gelten für den ganzen Betrieb oder ein Team, nicht je Bereich. „Andere Bereiche nur Status“ lässt sich noch nicht abbilden.
- Die Pflegedienstleitung sieht Bankverbindung und Rechnungen und darf Rechnungen ausstellen. Die Skizze schließt Bankdaten, SEPA und Abrechnungsdetails anderer Bereiche aus.
- Die Teamleitung kommt in der Skizze nicht vor. Sie sieht alle Kunden, aber weder Dokumente noch Verlauf.
- Betreuungskräfte sehen nur Kunden eigener Einsätze. Die Skizze sieht für Vertretungen eine Suche über alle Kunden vor.
- Die Verwaltung darf Datenschutzvorgänge und abweichende Kundenpreise nicht bearbeiten; die Skizze nennt dazu nichts.

## Impact

Flutter-App (`apps/app`), Komponentenkatalog, `docs/oberflaeche.md`. Kein Einfluss auf den Hive-Compose-Stack.
