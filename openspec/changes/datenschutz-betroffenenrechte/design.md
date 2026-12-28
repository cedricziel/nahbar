# Design

## Lebenszyklus eines Datensatzes

```
aktiv ──Löschen──▶ gelöscht            (keine Belege)
  │
  └───Archivieren──▶ archiviert ──Pflegefrist──▶ Pflegedoku gelöscht ──alle Fristen──▶ anonymisiert
```

Eine Anfrage `POST /{clients|employees}/{id}/erasure` entscheidet selbst zwischen Löschen und Archivieren. Die Vorschau `GET …/erasure` zeigt vorher Modus, Fristen und Hinderungsgründe. Beides gilt nur für `office` und `pdl`.

**Belege** sind bei Kunden ausgestellte, bezahlte oder stornierte Rechnungen und dokumentierte Einsätze (begonnen oder abgeschlossen). Bei Mitarbeitenden sind es dokumentierte Einsätze, Fahrten, Reisekostenabrechnungen und Abwesenheiten.

**Hinderungsgründe** sind geplante Einsätze ab jetzt und laufende Zuordnungen. Wer löschen will, beendet zuerst den Vertrag oder trägt das Austrittsdatum ein. So löscht das System nie still einen Dienstplan.

Die Anfrage muss den vollständigen Namen („Vorname Nachname“) als Bestätigung mitschicken. Die App verlangt ihn als Eingabe, die API prüft ihn ein zweites Mal.

## Was wann gelöscht wird

| Daten                                                                                                                                | Archivieren (sofort)                                                                  | Ende Pflegefrist | Ende aller Fristen    |
| ------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------- | ---------------- | --------------------- |
| Kunde: Telefon, E-Mail, Notizen, Kontakte, Notizen der Zuordnungen                                                                   | gelöscht                                                                              |                  |                       |
| Kunde: Rechnungsentwürfe                                                                                                             | gelöscht                                                                              |                  |                       |
| Kunde: Einsatznotizen, Unterschriften, Fotos, Sprachmemos                                                                            |                                                                                       | gelöscht         |                       |
| Kunde: Name, Geburtsdatum, Anschrift, Koordinaten, Pflegegrad, Versichertennummer, Vertragsdokumente, Geotags, Kopien im Audit-Trail |                                                                                       |                  | ersetzt oder gelöscht |
| Mitarbeitende: Telefon, E-Mail, Qualifikationen, Notizen der Abwesenheiten                                                           | gelöscht                                                                              |                  |                       |
| Mitarbeitende: Name, Wohnanschrift, Koordinaten, Fahrtbezeichnungen und -koordinaten, Kopien im Audit-Trail                          |                                                                                       |                  | ersetzt oder gelöscht |
| Zugang der Person                                                                                                                    | gesperrt, Name und E-Mail pseudonymisiert, Passwort, API-Schlüssel und Links gelöscht |                  |                       |
| Rechnungen, Rechnungspositionen, Mahnungen, Beträge, Zeiten, Kilometer                                                               | bleiben                                                                               | bleiben          | bleiben               |

Name, Anschrift und Versichertennummer bleiben bis zum Ende der Abrechnungsfrist, weil Rechnungs-PDFs und der Leistungsnachweis sie aus dem Stammsatz lesen. Ein nach der Anonymisierung erzeugtes PDF zeigt das Pseudonym.

Die Kopien im Audit-Trail (`before`, `after`) eines anonymisierten Datensatzes werden geleert; Aktion, Zeit und handelnde Person bleiben. Einträge dieser Funktion selbst enthalten keine Personendaten und bleiben vollständig.

## Fristen

- **Pflegedokumentation:** `tenants.care_record_retention_years`, Standard 3, erlaubt 1 bis 30. Sie läuft ab dem Ende des Kalenderjahres des letzten dokumentierten Einsatzes. Die richtige Dauer hängt vom Rahmenvertrag und den Landesvorgaben des Trägers ab; der Standard ist ein Vorschlag, kein Rechtsrat.
- **Abrechnungsunterlagen:** `tenants.billing_record_retention_years`, Standard 8, erlaubt 8 bis 30 (§ 147 AO, § 257 HGB). Bis Dezember 2026 waren es 10. Der neue Standard gilt nur für neue Mandanten: Jeder bestehende Mandant hat seine Frist gespeichert, und eine gewählte 10 lässt sich nicht von der alten Vorgabe unterscheiden. So löscht die Umstellung nichts früher. Festgeschriebene Rechnungen behalten das beim Ausstellen gesetzte Ende ihrer Frist; die Anonymisierung eines Kunden wartet darauf, auch wenn das Büro die Frist danach verkürzt. Bei Kunden läuft sie ab dem Ende des Jahres der letzten ausgestellten Rechnung. Bei Mitarbeitenden ab dem Ende des Jahres des letzten Belegs (Einsatz, Fahrt, Abrechnung, Abwesenheit), weil Arbeitszeiten und Reisekosten Lohnunterlagen sind.

Eine Frist ist abgelaufen ab dem 1. Januar des Jahres „letzter Beleg + Frist + 1“. Ohne Beleg einer Art gilt die Frist dieser Art als abgelaufen. Die Anonymisierung wartet auf das spätere der beiden Daten. Die Fristen werden bei jedem Lauf neu berechnet; eine Änderung der Einstellung wirkt deshalb auch für bereits archivierte Datensätze.

## Datenbank

Migration `021_data_subject_rights.sql`:

- `clients.archived_at`, `clients.care_records_erased_at`, `clients.anonymized_at`; `employees.archived_at`, `employees.anonymized_at`.
- Die beiden Fristen in `tenants`, mit `UPDATE`-Recht der Anwendung nur auf diese Spalten.
- Drei `SECURITY DEFINER`-Funktionen für das, was die Anwendungsrolle sonst nicht darf: Zugänge pseudonymisieren (`users.name`, `users.email`), Fotos und Sprachmemos sowie Vertragsdokumente löschen. Die Tabellen bleiben für die Anwendung nur lesbar und erweiterbar. Jede Funktion arbeitet nur im Mandanten aus `app.tenant_id`.

## Auskunft

Das ZIP enthält je Bereich eine JSON-Datei mit allen gespeicherten Spalten, dazu die Dateien und eine `LIESMICH.txt`. Ausgelassen werden Passwort-Hashes, Sitzungsversionen, Schlüssel-Hashes und Einladungslinks. Die Auskunft einer Mitarbeiter:in enthält ihre Einsätze ohne Notizen, Unterschriften und Dateien, denn diese sind Gesundheitsdaten der Kundinnen und Kunden (Art. 15 Abs. 4). Das ZIP entsteht im Speicher; die Größe ist durch die Upload-Grenzen (50 Dokumente, Anhänge je Einsatz) beschränkt.

## Löschjob

`internal/retention` bekommt `Erase`: je Mandant eine Transaktion mit gesetztem Mandantenkontext, wie die Standortlöschung. Er verarbeitet archivierte, noch nicht anonymisierte Datensätze, deren Frist abgelaufen ist, schreibt für jeden Schritt einen Audit-Eintrag ohne handelnde Person und ist idempotent. Die API startet ihn täglich, `cmd/retention` einmal von Hand. Der Archivieren-Endpunkt führt sofort fällige Schritte gleich mit aus, damit ein alter Datensatz nicht auf den nächsten Lauf wartet.

## Deployment

Nur die Migration; der Hive-Compose-Stack ändert sich nicht. Die Standortlöschung bleibt über `RETENTION_LOCATION_DAYS` abschaltbar, die Fristenlöschung läuft immer.
