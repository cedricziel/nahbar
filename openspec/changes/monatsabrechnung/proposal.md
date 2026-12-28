# Proposal

## Why

Mit 60 Kundinnen und Kunden wiederholt das Büro jeden Monat pro Person dieselben Schritte: Entwurf erzeugen, ausstellen, Rechnungs-PDF und Leistungsnachweis herunterladen, drucken. Es gibt keinen Lauf „alle Kunden für November“, kein Paket je Pflegekasse und keine Übersicht, welche Kunden vorher noch Stammdaten oder Unterschriften brauchen. `POST /invoices/generate` nimmt genau eine `clientId`; die App arbeitet Kunde für Kunde.

## What Changes

- **Vorschau eines Monats:** listet jede Kundin und jeden Kunden mit abrechenbaren, abgeschlossenen und noch nicht abgerechneten Einsätzen im Monat, gruppiert nach Kostenträger (je Pflegekasse, Sozialamt usw., Selbstzahler), mit Summen je Kunde und je Kostenträger. Je Kunde stehen die Hinderungsgründe, die das Ausstellen heute auslösen würde: fehlende Versichertennummer, fehlende Bankverbindung des Dienstes, Einsätze ohne Unterschrift, Abtretungserklärung deckt den Monat nicht, Budget überschritten, Monat noch nicht zur Abrechnung freigegeben (Change `leistungsfreigabe`).
- **Lauf:** erzeugt für alle ausgewählten Kunden in einer Aktion Entwürfe mit derselben Logik wie die Einzelerzeugung und stellt jeden Entwurf aus, der die Prüfungen ohne Bestätigung besteht. Jede Kundin wird für sich ganz oder gar nicht verarbeitet; Fehler stehen je Kunde mit deutschem Grund im Ergebnis. Ein Entwurf, der nicht ausgestellt werden kann, bleibt als Entwurf stehen, damit das Büro ihn wie bisher einzeln mit Bestätigung ausstellt.
- **Paket je Kostenträger:** ein PDF mit Deckblatt (Kostenträger, Monat, Liste der Rechnungen, Gesamtsumme) und danach je Kunde Rechnung, Leistungsnachweis und, falls in den Kundendokumenten hinterlegt, die Abtretungserklärung. Alternativ dieselben Dateien als ZIP. Enthalten sind die ausgestellten und bezahlten Rechnungen des Monats.
- **Unterschriebene Leistungsnachweise:** ein PDF mit allen digital unterschriebenen Leistungsnachweisen des Monats, über alle Kostenträger und Selbstzahler und unabhängig von ausgestellten Rechnungen. Die Seite nennt vorher, wie viele Kunden ohne digitale Unterschrift fehlen.
- **App:** Seite „Monatsabrechnung“ für Berechtigte mit Monatswahl, Vorschau, Auswahl, Lauf und Download je Kostenträger, nutzbar bei 320 px und 1280 px Breite; Eintrag in der Befehlspalette.

Nicht-Ziele:

- Kein Versand (E-Mail, DTA/Datenträgeraustausch nach § 302 SGB V); das Paket wird heruntergeladen.
- Keine Bestätigungen im Lauf (unsignierte Einsätze, Abtretung, Budgetüberschreitung); solche Fälle bleiben Entwurf und werden einzeln ausgestellt.
- Keine gespeicherten Lauf-Datensätze; Vorschau und Paket leiten sich aus Einsätzen und Rechnungen ab.
- Bereits vorhandene Entwürfe werden vom Lauf nicht ausgestellt; ihre Einsätze sind schon gebunden und erscheinen nicht in der Vorschau.
- Keine Änderung an den Abrechnungsregeln selbst. Einzige Ausnahme ist der Hinderungsgrund „Leistungen nicht zur Abrechnung freigegeben“ aus dem Change `leistungsfreigabe`.

## Capabilities

### New Capabilities

- `monatsabrechnung`: Vorschau, Lauf und Paket je Kostenträger für einen Monat.

### Modified Capabilities

Keine.

## Impact

- **Backend:** neue Endpunkte unter `/api/v1/invoices/billing-run` im Modul `abrechnung`; Vorschau und Paket mit `rechnungen.erstellen`, Lauf mit `rechnungen.ausstellen` und zusätzlich `rechnungen.erstellen`. Die bestehende Erzeugung und das Ausstellen werden aufgerufen, nicht dupliziert. Neue Abhängigkeit zum Zusammenführen von PDFs.
- **Datenbank:** keine Migration.
- **Frontend:** neue Seite, Route, Navigationseintrag und Paletteneintrag; Widget-Tests bei 320 px und 1280 px.
- **Datenschutz:** Das Paket enthält Gesundheits- und Versichertendaten und wird nur an Berechtigte ausgeliefert; die Abtretungserklärung nur, wenn der Zugang Kundendokumente lesen darf. Nichts wird zusätzlich gespeichert.
- **Deployment:** keine Änderung am Hive-Compose-Stack.
