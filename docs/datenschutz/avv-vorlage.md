# Auftragsverarbeitungsvertrag, Vorlage (Gliederung)

> **Vorlage, keine Rechtsberatung.** Dieses Dokument ist eine Gliederung mit Platzhaltern für einen Vertrag nach Art. 28 DSGVO zwischen einem Betreuungsdienst (Verantwortlicher) und dem Betreiber von Nahbar (Auftragsverarbeiter). Es ist weder vollständig noch rechtsverbindlich formuliert. Eine Rechtsanwältin oder ein Rechtsanwalt oder die oder der Datenschutzbeauftragte muss den Vertrag prüfen und die Klauseln ausformulieren, bevor jemand ihn unterschreibt. Die Verarbeitung von Gesundheits- und Sozialdaten stellt besondere Anforderungen, die diese Gliederung nicht abdeckt.

Platzhalter stehen in eckigen Klammern: `[so]`. Technische Angaben zum System stammen aus dem Code (Stand 2026-12-04, Commit `2eebd27`). Sie beschreiben, was die Software tut, nicht, was der Betreiber zusichert. Was der Betreiber zusichert, trägt er selbst in die Anlagen ein.

Die Vorlage geht vom aktuellen Betriebsmodell aus: ein Betreiber hostet die Software auf eigener Hardware (TrueNAS-Host "Hive") und erreicht sie über einen Pangolin-Tunnel. Wer das Modell ändert, passt Abschnitt 6 und die Anlagen an. Siehe [Betriebshandbuch](../betrieb/betriebshandbuch.md) und [Verarbeitungsverzeichnis](verarbeitungsverzeichnis.md).

## Kopf

| Feld                                  | Eintrag                                                |
| ------------------------------------- | ------------------------------------------------------ |
| Verantwortlicher (Auftraggeber)       | `[Name, Anschrift, Vertretung des Betreuungsdienstes]` |
| Auftragsverarbeiter (Auftragnehmer)   | `[Name, Anschrift, Vertretung des Betreibers]`         |
| Hauptvertrag                          | `[Nutzungs- oder Hostingvertrag, Datum, Nummer]`       |
| Datenschutzbeauftragte (beide Seiten) | `[Name, Kontakt]`                                      |
| Vertragsbeginn                        | `[Datum]`                                              |

## 1. Gegenstand und Dauer

Regelungsinhalt: Der Auftragnehmer betreibt für den Auftraggeber die Software Nahbar und verarbeitet dabei personenbezogene Daten in dessen Auftrag. Die Laufzeit folgt dem Hauptvertrag. Der Vertrag endet nicht vor der Rückgabe oder Löschung der Daten nach Abschnitt 9.

Platzhalter: `[Laufzeit, Kündigungsfristen]`.

## 2. Art, Zweck und Umfang der Verarbeitung

Regelungsinhalt: Welche Tätigkeiten der Auftragnehmer ausführt. Vorschlag aus dem Betriebsmodell:

- Bereitstellung der Anwendung (Server, Datenbank, Reverse Proxy, TLS-Terminierung).
- Betrieb, Updates und Migrationen der Datenbank.
- Datensicherung und Wiederherstellung.
- Fehleranalyse in Logs und Datenbank auf Weisung des Auftraggebers.

Nicht Gegenstand, sofern der Auftraggeber es nicht gesondert beauftragt: fachliche Pflege von Stammdaten, Rechnungsversand, Support gegenüber Endnutzern `[prüfen]`.

Der Auftragnehmer hat technisch Zugriff auf alle Daten der Datenbank, weil er den Host und die Datenbank betreibt. Die Mandantentrennung in der Software trennt Mandanten voneinander, nicht vom Betreiber. Der Vertrag muss diesen Zugriff ausdrücklich regeln, etwa als Zweckbindung, Protokollierung und Genehmigungspflicht.

## 3. Art der Daten und Kreis der Betroffenen

Regelungsinhalt: Aufzählung nach Anlage 1. Aus dem Datenmodell ergeben sich diese Kategorien:

| Betroffene                         | Datenarten (Kurzfassung)                                                                                                                          |
| ---------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------- |
| Kundinnen und Kunden, Selbstzahler | Name, Geburtsdatum, Anschrift, Telefon, E-Mail, Pflegegrad, Notizen, Budgets, Kostenträger, Rechnungen, Mahnungen                                 |
| Kontaktpersonen, Bevollmächtigte   | Name und Kontaktdaten im Kundendatensatz                                                                                                          |
| Beschäftigte, ehrenamtlich Tätige  | Name, Kontakt, Privatanschrift, Beschäftigungsart, Stunden, Qualifikationen, Urlaub, Krankmeldungen, Fahrten, Geodaten von Check-in und Check-out |
| Nutzerinnen und Nutzer             | E-Mail, Passwort-Hash, Rolle, API-Schlüssel-Hashes, Audit-Einträge                                                                                |

Besondere Kategorien (Art. 9): Gesundheitsbezug in Pflegegrad, Notizen und Krankmeldungen. Platzhalter: `[Einordnung durch den Verantwortlichen]`.

## 4. Pflichten und Weisungsrecht des Auftraggebers

Regelungsinhalt: Der Auftraggeber bleibt verantwortlich für Rechtmäßigkeit, Rechtsgrundlagen und Betroffenenrechte. Weisungen ergehen in Textform. Der Auftragnehmer weist auf rechtswidrige Weisungen hin.

Platzhalter: `[Weisungsberechtigte Personen, Kontaktweg, Erreichbarkeit]`.

## 5. Pflichten des Auftragnehmers

Regelungsinhalt, je Punkt auszuformulieren:

1. Verarbeitung nur auf dokumentierte Weisung.
2. Vertraulichkeitsverpflichtung aller Personen mit Zugriff.
3. Technische und organisatorische Maßnahmen nach Abschnitt 7 und Anlage 2.
4. Unterstützung bei Anfragen Betroffener (Auskunft, Berichtigung, Löschung, Einschränkung, Übertragbarkeit). Die Software hat dafür keine Funktionen. Der Auftragnehmer müsste auf Weisung in der Datenbank arbeiten. Der Vertrag legt Fristen und Kosten fest: `[Frist, Kosten]`.
5. Unterstützung bei Datenschutz-Folgenabschätzung und Konsultation der Aufsichtsbehörde.
6. Meldung von Verletzungen des Schutzes personenbezogener Daten ohne schuldhaftes Zögern, spätestens `[nn Stunden]` nach Kenntnis, mit Mindestangaben nach Art. 33 Abs. 3.
7. Führen eines eigenen Verzeichnisses nach Art. 30 Abs. 2.
8. Benennung einer Ansprechperson: `[Name, Kontakt]`.

## 6. Unterauftragsverarbeiter

Regelungsinhalt: Genehmigung in allgemeiner oder konkreter Form, Informationspflicht bei Änderungen mit Widerspruchsfrist, Weitergabe der Pflichten.

Kandidaten aus dem Betriebsmodell, vom Auftragnehmer zu bestätigen (Anlage 3):

| Dienst                           | Wann beteiligt                                                           | Platzhalter                                            |
| -------------------------------- | ------------------------------------------------------------------------ | ------------------------------------------------------ |
| Hosting-Standort und Hardware    | immer, falls der Betreiber den Host nicht selbst besitzt                 | `[Rechenzentrum, Standort, Vertrag]`                   |
| Pangolin-Betreiber (Tunnel, TLS) | immer. Pangolin terminiert TLS und sieht den Klartext der Anfragen       | `[Wer betreibt die Pangolin-Instanz, Standort]`        |
| LLM-Anbieter                     | nur wenn `ASSISTANT_LLM_BASE_URL` und `ASSISTANT_LLM_MODEL` gesetzt sind | `[Anbieter, Standort, eigener AVV, Drittlandtransfer]` |
| Routing-Dienst (OSRM)            | nur wenn `OSRM_URL` auf einen fremden Server zeigt; der Dienst `osrm` im Stack ist Eigenbetrieb | `[Anbieter]`                         |
| Backup-Speicher                  | falls Sicherungen extern abgelegt werden                                 | `[Ort, Verschlüsselung]`                               |

Der LLM-Modus ist standardmäßig aus. Ohne diese Variablen verlassen keine Daten das System. Der Vertrag sollte festlegen, dass der Auftragnehmer den Modus nur auf schriftliche Weisung des Auftraggebers einschaltet.

## 7. Technische und organisatorische Maßnahmen

Regelungsinhalt: Verweis auf Anlage 2. Als Ausgangspunkt dient der Abschnitt "Technische und organisatorische Maßnahmen" im [Verarbeitungsverzeichnis](verarbeitungsverzeichnis.md#6-technische-und-organisatorische-maßnahmen). Dort steht, was die Software erzwingt. Maßnahmen des Betriebs (Zutritt zum Server, Verschlüsselung des Datasets, Zugriffskonten auf Hive und Pangolin, Backup-Schutz, Patchstand) kann nur der Auftragnehmer beschreiben.

## 8. Kontrollrechte und Nachweise

Regelungsinhalt: Auskunfts- und Prüfrechte des Auftraggebers, Vor-Ort-Kontrollen nach Ankündigung, Nachweise durch Zertifikate oder Prüfberichte. Platzhalter: `[Ankündigungsfrist, Häufigkeit, Kostenregelung]`.

## 9. Löschung und Rückgabe nach Vertragsende

Regelungsinhalt: Rückgabe oder Löschung aller Daten nach Wahl des Auftraggebers, Löschnachweis, Löschung von Sicherungen.

Technische Hinweise für die Formulierung:

- Die Daten liegen in einem Docker-Volume (`pgdata`) und in Sicherungsdateien aus `pg_dump`. Beide sind zu erfassen.
- Rückgabe ist ein Datenbank-Dump. Ein strukturierter Export je Betroffenem existiert nicht.
- Fristen für Sicherungen: `[Aufbewahrungsdauer der Backups]`.
- Gesetzliche Aufbewahrungspflichten des Auftraggebers (Rechnungen, Lohnunterlagen) gehen vor. Der Auftraggeber sichert diese Daten vor Vertragsende selbst.

## 10. Drittlandübermittlung

Regelungsinhalt: Verarbeitung nur innerhalb von EU und EWR, sofern nicht ausdrücklich vereinbart. Bei Übermittlung in Drittländer Garantien nach Kapitel V (Angemessenheitsbeschluss, Standardvertragsklauseln). Platzhalter: `[Standorte der Server, des Pangolin-Hosts und der Unterauftragnehmer]`.

## 11. Haftung, Vergütung, Schlussbestimmungen

Platzhalter: `[Haftungsregelung, Vergütung, Rangfolge zum Hauptvertrag, Schriftform, salvatorische Klausel, Gerichtsstand]`. Alles hier ist Sache der Juristen.

## Anlage 1: Gegenstand, Daten, Betroffene

Auszufüllen aus dem Verarbeitungsverzeichnis des Verantwortlichen. Siehe Tabelle in Abschnitt 3.

## Anlage 2: Technische und organisatorische Maßnahmen

Zwei Spalten: "Durch die Software erzwungen" (aus dem Verarbeitungsverzeichnis übernehmen) und "Durch den Betrieb zugesichert".

| Bereich                         | Durch die Software erzwungen (Stand Code)                                                                            | Durch den Betrieb zugesichert                                  |
| ------------------------------- | -------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------- |
| Zutritt                         | nicht Gegenstand der Software                                                                                        | `[Serverstandort, Zutrittsregelung]`                           |
| Zugang                          | bcrypt-Passwörter, Login-Begrenzung, JWT mit Ablauf, API-Schlüssel gehasht                                           | `[Zugang zum Host, SSH-Schlüssel, Admin-Konten, MFA]`          |
| Zugriff                         | Rollen, Team- und Objektprüfung, Row-Level-Security je Mandant                                                       | `[Wer darf in die Datenbank, Protokollierung dieser Zugriffe]` |
| Weitergabe                      | TLS bis Pangolin. Dahinter HTTP im Compose-Netz und im LAN auf Port 8088 `[prüfen]`                                  | `[Tunnelverschlüsselung, Zertifikatsverwaltung]`               |
| Eingabe und Nachvollziehbarkeit | Audit-Trail schreibender Aktionen                                                                                    | `[Aufbewahrung der Audit-Daten, Schutz vor Manipulation]`      |
| Auftragskontrolle               | nicht Gegenstand der Software                                                                                        | `[Weisungsprozess]`                                            |
| Verfügbarkeit                   | Health-Checks, Neustart durch Docker                                                                                 | `[Backup-Intervall, Aufbewahrung, Restore-Test, USV]`          |
| Trennung                        | Mandantentrennung durch RLS. Demo-Mandanten und Produktivmandanten teilen sich eine Datenbank, sofern nicht getrennt | `[Trennung von Test und Produktion]`                           |
| Verschlüsselung ruhender Daten  | keine auf Anwendungsebene                                                                                            | `[Dataset-Verschlüsselung, Backup-Verschlüsselung]`            |

## Anlage 3: Unterauftragsverarbeiter

| Name  | Anschrift | Leistung | Standort | Datum der Genehmigung |
| ----- | --------- | -------- | -------- | --------------------- |
| `[ ]` | `[ ]`     | `[ ]`    | `[ ]`    | `[ ]`                 |

## Anlage 4: Ansprechpersonen und Notfallkontakte

| Rolle                                     | Name  | Telefon | E-Mail | Erreichbarkeit |
| ----------------------------------------- | ----- | ------- | ------ | -------------- |
| Weisungsberechtigte Person (Auftraggeber) | `[ ]` | `[ ]`   | `[ ]`  | `[ ]`          |
| Ansprechperson Betrieb (Auftragnehmer)    | `[ ]` | `[ ]`   | `[ ]`  | `[ ]`          |
| Datenschutzbeauftragte/r Auftraggeber     | `[ ]` | `[ ]`   | `[ ]`  | `[ ]`          |
| Datenschutzbeauftragte/r Auftragnehmer    | `[ ]` | `[ ]`   | `[ ]`  | `[ ]`          |
| Meldeweg bei Datenpanne                   | `[ ]` | `[ ]`   | `[ ]`  | `[ ]`          |

## Offene Punkte vor der Unterschrift

1. Juristische Prüfung und Ausformulierung aller Klauseln.
2. Klären, wer Auftraggeber und wer Auftragnehmer ist, wenn Betreiber und Betreuungsdienst personell oder gesellschaftsrechtlich verbunden sind.
3. Klären, ob für Hosting, Pangolin und LLM-Anbieter eigene Verträge vorliegen.
4. Pflichten aus der Schweigepflicht (zum Beispiel § 203 StGB, soweit auf den Betreuungsdienst anwendbar) prüfen lassen. Das ist nicht Teil dieser Gliederung.
5. Anlagen mit dem Betreiber ausfüllen, besonders die Spalte "Durch den Betrieb zugesichert".
