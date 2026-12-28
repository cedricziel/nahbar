# Spec Delta

## Purpose

Fachliche Vorgänge und Änderungen an Geschäftsdaten als Ereignisse signiert an externe Systeme des Mandanten zustellen.

## ADDED Requirements

### Requirement: Ereigniskatalog

Das System SHALL einen festen Katalog abonnierbarer Ereignistypen führen und ihn `office` mit Beschreibung zum Abruf anbieten. Ereignisse MUST ausschließlich aus dem Änderungsprotokoll (Zeilenänderungen und fachliche Vorgänge) entstehen. Der Katalog MUST für Kunden, Mitarbeitende, Kostenträger, Leistungsarten, Zuordnungen, Einsätze, Abwesenheiten und Rechnungen die Typen `<entität>.created`, `<entität>.updated` und `<entität>.deleted` enthalten sowie mindestens die Vorgangstypen `visit.rescheduled`, `visit.substituted`, `visit.checked_in`, `visit.checked_out`, `schedule.published`, `absence.approved`, `absence.rejected`, `absence.cancelled`, `invoice.generated`, `invoice.issued`, `invoice.paid`, `invoice.cancelled`, `invoice.dunned`, `client.contract_ended` und `employee.exited`. Ereignisse zu Benutzern, Passwörtern, API-Schlüsseln, dem Assistenten, dem Chat, Fahrten, Fahrtkostenabrechnungen und Einstellungen MUST NOT abonnierbar sein.

#### Scenario: Katalog abrufen

- **WHEN** `office` die Ereignistypen abruft
- **THEN** erhält es alle abonnierbaren Typen mit Beschreibung und keinen Typ zu Benutzern oder API-Schlüsseln

#### Scenario: Internes Ereignis

- **WHEN** ein Benutzer sein Passwort ändert und ein Abonnement alle Typen abonniert hat
- **THEN** wird dafür kein Webhook zugestellt

#### Scenario: Zurückgerollte Änderung

- **WHEN** eine Anfrage fehlschlägt und ihre Transaktion zurückgerollt wird
- **THEN** wird für sie kein Webhook zugestellt

### Requirement: Webhook-Abonnements verwalten

Das System SHALL Benutzern der Rolle `office` erlauben, Webhook-Abonnements des eigenen Mandanten anzulegen, aufzulisten, zu ändern, zu pausieren, zu löschen und ihr Signaturgeheimnis zu rotieren. Ein Abonnement MUST eine HTTPS-URL und mindestens einen Ereignistyp aus dem Katalog haben. Das Geheimnis MUST nur in der Antwort auf Anlegen und Rotieren erscheinen und MUST NOT im Änderungsprotokoll stehen.

#### Scenario: Abonnement anlegen

- **WHEN** `office` ein Abonnement für `https://erp.example.org/hook` mit `invoice.issued` anlegt
- **THEN** antwortet das System mit dem Abonnement und einem Geheimnis, das in späteren Abrufen fehlt

#### Scenario: Unsichere oder interne URL

- **WHEN** `office` `http://erp.example.org/hook` oder eine URL auf eine private Adresse angibt
- **THEN** lehnt das System das Abonnement ab

#### Scenario: Unberechtigte Rolle

- **WHEN** ein Benutzer der Rolle `pdl`, `teamlead`, `field` oder `client` Abonnements abruft oder anlegt
- **THEN** lehnt das System die Anfrage ab

#### Scenario: Anderer Mandant

- **WHEN** `office` eines Mandanten die ID eines Abonnements eines anderen Mandanten abruft
- **THEN** antwortet das System, als gäbe es das Abonnement nicht

### Requirement: Signierte Zustellung

Das System SHALL jedes Ereignis einer abgeschlossenen Transaktion an jedes aktive Abonnement desselben Mandanten zustellen, das den Typ abonniert hat. Die Nutzlast MUST Typ, Zeitpunkt, Ereignis-ID, fortlaufende Nummer, Entität, Auslöser und den vollständigen Zustand der Entität nach der Änderung enthalten. Jede Zustellung MUST mit dem Geheimnis des Abonnements per HMAC-SHA256 über Ereignis-ID, Zeitstempel und Nutzlast signiert sein. Standortdaten MUST NOT in der Nutzlast stehen. Ein Ereignis einer später abgeschlossenen Transaktion MUST auch dann zugestellt werden, wenn seine Nummer kleiner ist als die bereits zugestellter Ereignisse.

#### Scenario: Zustellung

- **WHEN** eine Mitarbeiterin bei einem Einsatz eincheckt und ein Abonnement `visit.checked_in` hat
- **THEN** erhält die URL einen POST mit dem Einsatz ohne Koordinaten und einer gültigen Signatur

#### Scenario: Nicht abonnierter Typ

- **WHEN** eine Rechnung bezahlt wird und das einzige Abonnement nur `visit.checked_in` hat
- **THEN** wird nichts zugestellt

#### Scenario: Späte Transaktion

- **WHEN** eine Transaktion mit kleinerer Nummer erst nach einer anderen abgeschlossen wird
- **THEN** werden die Ereignisse beider Transaktionen zugestellt

#### Scenario: Pausiertes Abonnement

- **WHEN** ein Ereignis eintritt, während das passende Abonnement pausiert ist
- **THEN** wird es diesem Abonnement auch nach dem Fortsetzen nicht zugestellt

### Requirement: Wiederholung und Zustellprotokoll

Das System SHALL eine Zustellung nur bei einer 2xx-Antwort als erfolgreich werten und sie sonst mit wachsendem Abstand über etwa zwei Tage wiederholen, insgesamt höchstens acht Versuche einschließlich des ersten. Danach MUST die Zustellung als fehlgeschlagen gelten. `office` MUST das Zustellprotokoll je Abonnement mit Status, Versuchen, letztem HTTP-Status und Zeitpunkt sehen und eine Zustellung erneut auslösen können. Nach 50 aufeinanderfolgenden fehlgeschlagenen Zustellungen MUST das System das Abonnement pausieren. Beim Pausieren, automatisch wie von Hand, MUST das System die noch wartenden Zustellungen des Abonnements als fehlgeschlagen markieren, damit `office` sie nach dem Fortsetzen von Hand erneut auslösen kann. Das Protokoll MUST keine Nutzlast speichern und MUST nach 30 Tagen gelöscht werden.

#### Scenario: Empfänger vorübergehend nicht erreichbar

- **WHEN** die URL zweimal mit 503 antwortet und beim dritten Versuch mit 200
- **THEN** zeigt das Protokoll die Zustellung als erfolgreich nach drei Versuchen

#### Scenario: Erneut senden

- **WHEN** `office` eine fehlgeschlagene Zustellung erneut auslöst
- **THEN** stellt das System dasselbe Ereignis mit derselben Ereignis-ID erneut zu

#### Scenario: Testereignis

- **WHEN** `office` für ein Abonnement ein Testereignis auslöst
- **THEN** erhält die URL ein signiertes Ereignis `webhook.test` und das Protokoll zeigt das Ergebnis

#### Scenario: Zustellprotokoll mit ungültigem Filter

- **WHEN** das Zustellprotokoll mit einem `limit`, der keine ganze Zahl von 1 bis 200 ist, einem `status` außerhalb von `pending`, `succeeded` und `failed` oder einem unbekannten Filter abgerufen wird
- **THEN** antwortet die API mit `400 Bad Request` und einer deutschen Meldung, statt die ungefilterte Liste zu liefern

### Requirement: Webhooks in der App

Die App SHALL Benutzern der Rolle `office` unter Einstellungen eine Seite „Webhooks“ anbieten, auf der sie Abonnements anlegen, bearbeiten, pausieren, löschen, das Geheimnis rotieren, ein Testereignis senden und das Zustellprotokoll ansehen können. Beim Anlegen MUST die App darauf hinweisen, dass der Empfänger Personendaten erhält und ein Auftragsverarbeiter des Mandanten ist, und das Geheimnis einmalig zum Kopieren anzeigen.

#### Scenario: Geheimnis kopieren

- **WHEN** `office` ein Abonnement in der App anlegt
- **THEN** zeigt die App das Geheimnis einmal mit Kopierschaltfläche und danach nicht mehr

#### Scenario: Andere Rolle

- **WHEN** ein Benutzer der Rolle `pdl` die App öffnet
- **THEN** sieht er die Seite „Webhooks“ nicht
