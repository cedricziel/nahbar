# Proposal

## Why

Kostenträger zahlen langsamer als Privatkunden. Der Betrieb hat aber nur ein Zahlungsziel für alle Rechnungen, vorgegeben 14 Tage. Cedric hat am 28. Dezember 2026 entschieden: „Privat: 10 Tage, Kassen: 28 Tage“, als zwei Werte des Betriebs.

## What Changes

- Das Zahlungsziel des Betriebs teilt sich in „Privat“ (Vorgabe 10 Tage) und „Kostenträger“ (Vorgabe 28 Tage).
- Ein Kostenträger kann auf seiner Detailseite ein eigenes Zahlungsziel haben.
- Betriebe, die noch die alte Vorgabe von 14 Tagen haben, erhalten die neuen Vorgaben. Betriebe mit einem anderen Wert behalten ihn für beide.

Nicht-Ziele:

- Ein eigenes Zahlungsziel je Kunde oder je Budget.
- Änderung der Fälligkeit ausgestellter Rechnungen.

## Capabilities

### Modified Capabilities

- `zahlungsziel`: zwei Werte des Betriebs und ein eigener Wert je Kostenträger.

## Impact

- **Backend:** Migration, Fälligkeit beim Ausstellen und beim Eigenanteil einer geteilten Rechnung.
- **Frontend:** Rechnungsdaten, Detailseite des Kostenträgers, Hinweis im Mahnwesen.
- **Deployment:** Migration. Ab dem Deploy gelten die neuen Vorgaben für neu ausgestellte Rechnungen.
