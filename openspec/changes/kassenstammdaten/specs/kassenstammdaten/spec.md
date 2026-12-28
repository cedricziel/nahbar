# Spec Delta

## Purpose

Das Büro pflegt je Kasse, welche Budgets sie zahlt, wohin welche Rechnung geht und wer dort zuständig ist.

## ADDED Requirements

### Requirement: Seite Kassen und Kostenträger

Die App SHALL eine Seite „Kassen & Kostenträger“ mit durchsuchbarer Liste (Name, Art, IK-Nummer, Ort, Zahl der Kunden) und einer Detailseite je Kostenträger haben. Die Detailseite MUST oben die Kasse mit Name, Art, IK-Nummer, Anschrift, Telefon, E-Mail und Hauptansprechpartner zeigen, darunter je Budget eine Zeile mit der Auswahl, wer zahlt, danach weitere Ansprechpartner, Zahlungsziel und Notizen. Ändern MUST nur mit `kataloge.bearbeiten` möglich sein und MUST protokolliert werden. Ein Kostenträger mit Kunden oder Rechnungen oder einer, an den ein anderer Kostenträger Rechnungen schickt, MUST NOT gelöscht, sondern nur deaktiviert werden können.

#### Scenario: Kasse anlegen

- **WHEN** Matthias „AOK Musterland“ mit Art „Pflegekasse“, IK-Nummer, Anschrift und Telefon speichert
- **THEN** steht sie in der Liste und im Kundendialog zur Auswahl

#### Scenario: Kasse mit Kunden löschen

- **WHEN** Matthias eine Kasse mit drei Kunden löschen will
- **THEN** lehnt das System das ab und bietet „Deaktivieren“ an

### Requirement: Budgets je Kostenträger

Je Kostenträger und Budget (Entlastungsbetrag, Verhinderungspflege, Umwandlungsanspruch) MUST genau eine Auswahl gelten: „Kasse zahlt selbst“, „Geht an andere Stelle“ oder „Wird nicht gezahlt“. Bei der Art „Pflegekasse“ MUST „Kasse zahlt selbst“ vorausgewählt sein. Bei jeder anderen Art MUST NOT etwas vorausgewählt sein: Bis das Büro wählt, MUST „Noch nicht festgelegt“ stehen, und die Detailseite MUST zum Speichern je Budget eine Auswahl verlangen. Bei „Geht an andere Stelle“ MUST das Büro einen vorhandenen Kostenträger wählen oder eine neue Stelle erfassen können. Wählt das Büro beim Kunden ein Budget mit „Wird nicht gezahlt“, MUST das System warnen und die Rechnung über dieses Budget nicht an ihn ausstellen; die Abrechnung MUST das Budget wie ein aufgebrauchtes überspringen (siehe `budgetkaskade`).

#### Scenario: Budget nicht gezahlt

- **WHEN** bei „AOK Musterland“ der Umwandlungsanspruch auf „Wird nicht gezahlt“ steht und Nicole ihn bei Frau Meier wählt
- **THEN** nennt der Dialog „AOK Musterland zahlt dieses Budget nicht“

#### Scenario: Sozialamt ohne Vorauswahl

- **WHEN** Matthias „Sozialamt Musterstadt“ mit Art „Sozialamt“ anlegt und kein Budget auswählt
- **THEN** steht je Budget „Noch nicht festgelegt“, und das Speichern nennt jedes Budget ohne Auswahl

### Requirement: Rechnungsweg je Budget

Bei „Kasse zahlt selbst“ MUST die Rechnung an die Kasse gehen, bei „Geht an andere Stelle“ an diese Stelle mit Name, Ansprechpartner, Anschrift, Telefon und E-Mail. Der Versandweg (E-Mail oder Post) MUST je Budget einstellbar sein. Das Rechnungskennzeichen der Kassen ist der Paragraf des Budgets; es MUST als Vertragsgrundlage auf der Rechnung stehen (siehe `vertragsgrundlage-rechnung`) und MUST NOT je Kasse eingegeben werden. Beim Ausstellen MUST die Rechnung an den Empfänger ihres Budgets gehen, und Anschrift, Versandweg und Paragraf MUST festgeschrieben werden. Bei Versandweg E-Mail MUST eine gültige Adresse hinterlegt sein.

#### Scenario: Rechnung an die Stelle des Budgets

- **WHEN** „AOK Musterland“ für Verhinderungspflege „Geht an andere Stelle: Abrechnungsstelle Nord“ per Post hat und die anderen Budgets selbst per E-Mail zahlt, und Frau Meiers März auf Entlastungsbetrag und Verhinderungspflege fällt
- **THEN** geht die Rechnung zum Entlastungsbetrag per E-Mail an AOK Musterland, und die zur Verhinderungspflege trägt die Anschrift der „Abrechnungsstelle Nord“ und steht auf der Liste „per Post zu versenden“

#### Scenario: Neue Anschrift ändert alte Rechnungen nicht

- **WHEN** Matthias die Anschrift der Abrechnungsstelle nach dem Ausstellen ändert
- **THEN** bleibt die ausgestellte Rechnung unverändert, und die nächste trägt die neue Anschrift

### Requirement: Ansprechpartner der Kasse

Je Kostenträger SHALL das Büro mehrere Ansprechpartner mit Name, Zuständigkeit, Telefon, E-Mail und Notiz führen können. Sie MUST beim Kunden und an der Rechnung mit einem Tipp erreichbar sein. Betreuungskräfte und Kunden MUST NOT sie sehen.

#### Scenario: Rückfrage zu einer Rechnung

- **WHEN** Matthias eine offene Rechnung zur Verhinderungspflege öffnet
- **THEN** zeigt sie den Ansprechpartner der Kasse mit der Zuständigkeit „Verhinderungspflege“ und seine Telefonnummer
