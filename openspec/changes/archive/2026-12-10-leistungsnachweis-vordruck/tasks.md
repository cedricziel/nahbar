# Tasks

Jede Task beginnt mit einem roten Test; erst danach folgt der Code. PDF-Tests prüfen den Text über `pdftest`.

## 1. Backend

- [x] 1.1 Monatsblatt im Querformat mit Kopf, Tagesraster, Summenspalte und leeren Tagen; Verifikation: PDF-Texttest „Monatsblatt für März“
- [x] 1.2 Zeile „Anfahrt“ aus der Pauschale je Einsatz, nur wenn vorhanden (setzt `anfahrtspauschale` voraus); Verifikation: PDF-Texttests „Anfahrt im Raster“ und „Ohne Anfahrtspauschale“
- [x] 1.3 Mehrere Einsätze und Doppelbesetzung in einer Zelle, Handzeichen aus dem Namen; Verifikation: PDF-Texttests „Zwei Einsätze an einem Tag“ und „Doppelbesetzung im Raster“
- [x] 1.4 Summen mit abgerechneten Stunden passend zur Rechnung; Verifikation: Integrationstest „Abgerechnete Stunden“ vergleicht Nachweis und Rechnungspositionen
- [x] 1.5 Kostenträger und Vertragsart aus Pflegekasse und Leistungskategorien, „Selbstzahler“ nur ohne Pflegekasse und Versichertennummer; Verifikation: PDF-Texttests „Vertragsart nach § 45b“, „Kein Selbstzahler bei Versicherten“, „Verhinderungspflege im selben Monat“
- [x] 1.6 Einsatzliste als zweiter Teil, Vermerk der Freigabe im Monatsblatt; Verifikation: PDF-Texttests „Einsätze einzeln unterschrieben“ und „Monatsunterschrift vermerkt“; bestehende Tests in `proof_test.go` und `billing_documents_stories_test.go` bleiben grün
- [x] 1.7 Journey-Test in `apps/api/internal/e2etest`: Monat mit drei Einsätzen, einem Doppeleinsatz und Anfahrtspauschale abrechnen, Nachweis zur Rechnung abrufen, Raster und Summen gegen die Rechnung prüfen

## 2. Verifikation und Auslieferung

- [x] 2.1 `verify.sh --unit` und `openspec validate --all` bestehen; `make score` sinkt nicht; ein Beispiel-PDF aus den Demo-Daten an Matthias zur Sichtprüfung
- [x] 2.2 Deploy auf Hive durch den Orchestrator und URL melden (https://nahbar.58lab.org) — deployt fcb01ff6 (Job 8566)
