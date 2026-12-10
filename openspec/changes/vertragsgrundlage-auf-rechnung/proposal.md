# Vertragsgrundlage auf Leistungsnachweis und Rechnung

## Why

Matthias hat am 10. Dezember 2026 auf die Frage A3 geantwortet:

> „Nein. Die Vertragsgrundlage muss aber auf Leistungsnachweis und Rechnung stehen.“

Eine eigene Vertragsart nach § 45a SGB XI braucht es also nicht. Der Leistungsnachweis nennt die Vertragsart schon (`contractKinds` in `apps/api/internal/pdf/proof_sheet.go:345`), aber nur „§ 45b SGB XI“ und „Verhinderungspflege § 39 SGB XI“. Ein privat abgerechneter Monat steht dort ebenfalls als „§ 45b SGB XI“. Die Rechnung an eine Pflegekasse druckt immer „Abrechnung nach § 45b SGB XI aufgrund Abtretungserklärung“ (`apps/api/internal/pdf/invoice.go:103`), auch für Verhinderungspflege; die Privatrechnung nennt keine Grundlage, und das Rechnungsdetail in der App zeigt sie nirgends.

## What Changes

- **Eine Ableitung für beide Dokumente.** Die Vertragsgrundlage ergibt sich aus Empfänger und Leistungen: Rechnung an einen Kostenträger → „§ 45b SGB XI“ und/oder „Verhinderungspflege § 39 SGB XI“ nach den Leistungen; Rechnung an die Kundin selbst → „Privat“.
- **Leistungsnachweis.** Ein privat abgerechneter Monat nennt „Privat“ statt „§ 45b SGB XI“; die Pflegekasse der Kundin bleibt genannt.
- **Rechnung (PDF).** Jede Rechnung trägt die Zeile „Vertragsgrundlage: …“. Bei Kostenträgern bleibt „aufgrund Abtretungserklärung“.
- **Rechnungsdetail (Bildschirm).** Das Detail zeigt dieselbe Vertragsgrundlage im Kopf.

## Nicht-Ziele

- Keine Vertragsart § 45a SGB XI (Umwandlungsanspruch); Matthias braucht sie nicht.
- Keine frei wählbare Vertragsart am Kunden oder an der Rechnung; sie bleibt abgeleitet.
- Keine Änderung an festgeschriebenen Rechnungen und Nachweisen; sie behalten ihren Inhalt.
- Keine Finanzierungskaskade über mehrere Töpfe (offene Frage A2).
