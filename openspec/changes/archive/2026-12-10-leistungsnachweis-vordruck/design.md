# Design

## Kontext

`pdf/proof.go` erzeugt den Leistungsnachweis im Hochformat als Einsatzliste. Er wird je Rechnung (`invoice_render.go`) und je Kunde und Monat (`handlers_proof.go`) aufgerufen. Kostenträger ist heute der Name des Kostenträgers am Kunden (`clientInsured`) bzw. an der Rechnung; ist dort ein Kostenträger vom Typ `self_payer` namens „Selbstzahler“ hinterlegt, steht genau das auf dem Nachweis. Die Leistungskategorie (`service_types.category`) unterscheidet bereits `verhinderungspflege` von den übrigen Leistungen.

## Entscheidungen

- **Ein PDF, zwei Teile.** Seite 1 (und bei Bedarf 2) ist das Monatsblatt im Querformat, danach folgt die bestehende Einsatzliste im Hochformat. Abruf, Dateiname und Rechte bleiben gleich, ebenso das PDF-Paket der Monatsabrechnung.
- **Raster.** 31 Tagesspalten passen im Querformat bei kleiner Schrift auf eine Seite. Mehrere Einsätze eines Tages stehen untereinander; die Zeilenhöhe wächst mit der größten Zahl an Einsätzen eines Tages im Monat.
- **Minuten.** Das Raster zeigt die tatsächlichen Minuten wie die Einsatzliste (Capability `abrechnungstakt`), die Summe darunter zusätzlich die abgerechneten Minuten (`billed_minutes` bzw. dieselbe Rundung bei nicht abgerechneten Einsätzen), damit der Nachweis zur Rechnung passt.
- **Anfahrt.** Die Zeile kommt aus dem Pauschalbetrag je Einsatz der Änderung `anfahrtspauschale`; ohne diese Änderung entfällt die Zeile.
- **Handzeichen.** Erster Buchstabe von Vor- und Nachname der Mitarbeitenden, in Großbuchstaben. Zwei gleiche Kürzel im selben Monat bleiben gleich; die Einsatzliste nennt den vollen Namen.
- **Vertragsart.** `verhinderungspflege` → „Verhinderungspflege § 39 SGB XI“, alle anderen Kategorien → „§ 45b SGB XI“. Die Kategorie § 45a (Umwandlungsanspruch) gibt es im Katalog nicht; sie steht auf der Entscheidungsliste.
- **Kostenträger.** Pflegekasse am Kunden (Typ `pflegekasse`, `private_insurance`), sonst der Kostenträger der Rechnung; „Selbstzahler“ nur ohne Pflegekasse und ohne Versichertennummer.

## Deployment

Keine Migration, keine Konfiguration; der Hive-Compose-Stack bleibt unverändert.

## Datenschutz und Aufbewahrung

Der Nachweis enthält dieselben Daten wie bisher plus das abgeleitete Kürzel. Er wird bei jedem Abruf erzeugt; für festgeschriebene Rechnungen gilt die Aufbewahrung der Änderung `festgeschriebene-rechnungen` (zehn Jahre).

## Antworten von Matthias (10.12.2026)

- Unterschriftszeile der Einrichtung (A11): Sie bleibt; sie flankiert die Freigabe des Leistungsnachweises bei der Abrechnung.
- § 45a als eigene Vertragsart (A3): Nein. Die Vertragsgrundlage muss aber auf Leistungsnachweis und Rechnung stehen; das regelt die Change `vertragsgrundlage-auf-rechnung`.
