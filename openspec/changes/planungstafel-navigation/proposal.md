## Why

Die Planungstafel ist Matthias' Hauptwerkzeug für die Auslastungsplanung, steckt aber als dritte Ansicht hinter „Auslastung“. Wer sie sucht, findet sie nicht über die Navigation.

## What Changes

- Neuer Eintrag „Planungstafel“ in der Gruppe „Mitarbeiter“ direkt nach „Dienstplan“, Pfad `/utilization/board`.
- Auf der Planungstafel ist „Planungstafel“ hervorgehoben, nicht „Auslastung“.
- Die Ansichtsumschaltung „Monat · Zwei Wochen · Planungstafel“ auf der Auslastung bleibt.

## Impact

- Spec `navigation-gruppen`: Reihenfolge der Gruppe „Mitarbeiter“.
- App: `screens/shell.dart` (Eintrag, Hervorhebung des längsten passenden Pfads), Navigationstests.
- Archivierung nach `fahrtkosten-bei-freigabe`, das dieselbe Anforderung ändert.
