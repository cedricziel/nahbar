# Lohnexport erst nach der Unterschrift

## Why

Der Lohnexport der Fahrtkosten (`GET /api/v1/travel-statements/export.csv`) enthält heute jede genehmigte Abrechnung, auch ohne Unterschrift der Kraft (`apps/api/internal/api/handlers_travel.go:643`, Szenario „Lohnexport mit Unterschriftsdatum“). Die Change `fahrtkostenabrechnung-unterschrift` ließ die Sperre bewusst offen. Matthias hat am 10. Dezember 2026 auf die Frage A16 („Darf das Büro Fahrtkosten erst auszahlen, wenn die Kraft unterschrieben hat?“) geantwortet:

> „Ja.“

Der Lohnexport ist in Nahbar der Weg zur Auszahlung; er darf also nur unterschriebene Abrechnungen enthalten.

## What Changes

- Der Lohnexport enthält nur genehmigte **und** unterschriebene Abrechnungen.
- Genehmigte Abrechnungen ohne Unterschrift fehlen im Export; die Fahrtkostenseite nennt sie vor dem Herunterladen mit Namen und Zeitraum, und der Export meldet ihre Zahl.
- Die Spalte „Unterschrieben am“ bleibt und ist im Lohnexport immer gefüllt.

## Nicht-Ziele

- Keine Änderung an Einzel-CSV und PDF einer Abrechnung; sie bleiben vor der Unterschrift abrufbar.
- Kein Status „ausgezahlt“ und keine Buchung der Auszahlung.
- Kein Export in eine Lohnsoftware (Format offen, A15).
- Keine Unterschrift durch das Büro anstelle der Kraft.
