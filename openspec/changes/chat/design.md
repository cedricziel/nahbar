# Design

## Kontext

Rollen, Berechtigungen und Module kommen aus `module-und-berechtigungen`. Das Änderungsprotokoll erfasst jede neue Tabelle mit Mandantenbezug von selbst (`implizite-protokollierung`). Die App kennt eine Warteschlange für Aktionen ohne Verbindung, aber keine laufende Verbindung zum Server. Sie meldet nach 15 Minuten ohne Eingabe ab.

## Entscheidungen

### Mitgliedschaft wird berechnet

Ein Raum speichert seine Art (`alle`, `rollen`, `personen`) und dazu Rollenschlüssel oder Zugänge. Bei `alle` und `rollen` ergibt sich die Mitgliedschaft bei jeder Anfrage aus den aktiven Zugängen des Personals. Neue Zugänge sind damit sofort dabei und gesperrte sofort draußen, ohne Abgleich. Nur `personen` speichert eine Liste.

Teams sind bewusst keine Art. Wer einen Raum für ein Team braucht, wählt die Personen aus; bei einem Teamwechsel muss die Auswahl von Hand angepasst werden.

### Berechtigungen

| Berechtigung | Admin | Geschäftsführung | Verwaltung | PDL | Teamleitung | Betreuungskraft |
| --- | --- | --- | --- | --- | --- | --- |
| `chat.nutzen` | ja | ja | ja | ja | ja | ja |
| `chatraeume.verwalten` | ja | ja | ja | ja | ja | nein |
| `chatnachrichten.loeschen` | ja | ja | nein | ja | nein | nein |

Admin, Geschäftsführung und Verwaltung erhalten neue Berechtigungen heute automatisch. `chatnachrichten.loeschen` muss für die Verwaltung deshalb ausdrücklich ausgenommen werden. Eigene Rollen der Art `personal` können alle drei Berechtigungen erhalten. Die Migration ergänzt `chat.nutzen` in bestehenden, sonst wäre Personal mit nur einer eigenen Rolle nicht automatisch dabei.

`chatraeume.verwalten` gewährt keinen Lesezugriff auf fremde Räume und erlaubt dort keine Änderung. Nur ein Raum ohne verwaltendes Mitglied lässt sich übernehmen, sichtbar für alle. Die Datenschutzsuche liest dagegen über Raumgrenzen hinweg; Anlass, Mindestlänge und Protokoll begrenzen sie.

### Löschen entfernt den Text überall

Beim Löschen verliert die Nachricht Text, Erwähnungen, Einsatzverweis und Reaktionen. Es bleiben Verfasser:in, Zeitpunkt sowie Person und Zeitpunkt der Löschung. Das Änderungsprotokoll würde den Text sonst als frühere Fassung behalten; Text, Erwähnungen, Einsatzverweis und Reaktionen stehen deshalb nicht im Änderungsprotokoll. Der Speicher für wiederholte Anfragen hebt die vollständige Antwort dauerhaft auf; die Antwort auf das Senden enthält daher nur Kennung und Zeitpunkt, nie den Text. Das Zugriffsprotokoll enthält ohnehin keine Inhalte.

### Aktualisierung

Die App fragt einen geöffneten Raum alle 5 Sekunden und sonst die Zähler alle 60 Sekunden ab, nur im Vordergrund. Das braucht keine neue Infrastruktur. Jede Anfrage erzeugt sonst einen Eintrag im Zugriffsprotokoll, der 10 Jahre bleibt; bei einem offenen Raum wären das 720 je Stunde. Erfolgreiche automatische Abfragen sind deshalb ausgenommen, das Öffnen eines Raums nicht. Der Lesestand steht aus demselben Grund nicht im Änderungsprotokoll. Eine laufende Verbindung kann das später ohne Änderung der Spec ersetzen.

### Ohne Verbindung

Die bestehende Warteschlange kennt nur Einsätze und sendet streng der Reihe nach. Nachrichten erhalten eine eigene Warteschlange mit einem einmaligen Schlüssel je Nachricht, damit ein fehlgeschlagener Anhang sie nicht aufhält. Wiederholtes Senden erzeugt keine doppelte Nachricht.

Auf dem Gerät liegen je Person nur noch nicht angenommene Nachrichten, vom verknüpften Einsatz ohne Kunde und Adresse. Abgelehnte Nachrichten stehen in Büro- und Feld-App zusätzlich über der Raumliste und markieren den Weg zum Chat, weil ihr Raum dann fehlen kann. Zwei Tabs im selben Browser teilen sich den Speicher ohne Abgleich: der zuletzt schreibende Tab gewinnt, eine im anderen Tab verworfene Nachricht kann wiederkehren. Doppelt ankommen kann keine.

### App

Büro-App: Seite `/chat` mit den Routen `/chat/:raum` und `/chat/:raum/:nachricht`. Feld-App: vierter Reiter zwischen „Woche“ und „Profil“, Raum und Antworten als eigene Seiten unter `/field/chat`, `/field/chat/:raum` und `/field/chat/:raum/:nachricht`. Ein geteilter Link öffnet je nach Rolle die passende Ansicht. „Neuer Raum“ ist ein kurzer Dialog mit durchsuchbarer Personenauswahl.

Die Abfrage eines geöffneten Raums holt die neuesten Einträge erneut, so viele wie angezeigt werden (50 bis 200), damit Reaktionen und Löschungen ankommen. Älteres ändert sich erst beim erneuten Öffnen. In der Raumliste steht vor der letzten Nachricht der Vorname. Zum Verknüpfen stehen die eigenen sichtbaren, veröffentlichten und nicht abgesagten Einsätze der letzten 7 und der nächsten 28 Tage zur Wahl. Die Demo ohne Server hat keinen Chat.

Im Büro stehen Räume, die übernommen werden können, als Knöpfe unter der Raumliste. „Raum ändern“ ist der Dialog „Neuer Raum“ mit den bisherigen Angaben; bei „Allgemein“ lässt sich nur der Zweck ändern, und das Öffnen eines Raums für alle wird vorher bestätigt. Personen, die gerade nicht teilnehmen können, lassen sich direkt in der Mitgliederliste entfernen.

## Datenschutz und Aufbewahrung

- Freitext ist nicht mit einer Kundin oder einem Kunden verknüpft. Berechtigte für Datenschutz brauchen deshalb eine Suche über alle Räume, die nur diesem Zweck dient und protokolliert wird.
- Die Frist ist standardmäßig unbefristet, weil der Auftraggeber es so entschieden hat. Mit Gesundheitsangaben ist das datenschutzrechtlich ungeklärt; die einstellbare Frist hält den Weg offen.
- Lesestand und Protokolle können Verhalten von Beschäftigten erkennbar machen. Hat ein Mandant einen Betriebsrat, ist dessen Beteiligung zu prüfen.
- Der Chat speichert keine Standortdaten und keine Rechnungsdaten. Deren Fristen ändern sich nicht.

## Deployment (Hive)

Additive Migration, keine neuen Dienste. Im Compose-Stack kommt nur die Variable `CHAT_ENABLED` hinzu (Standard: an). Mit `false` schaltet der Betreiber den Chat für die ganze Installation ab: Das Modul ist dann für alle Mandanten inaktiv und nicht wählbar, die Daten bleiben. Sonst bleibt das Modul je Mandant abschaltbar. Rückweg: vorheriges Image starten; die Tabellen bleiben ungenutzt liegen.

## Risiken

- **Gesundheitsdaten in Räumen für alle:** Es gibt bewusst keine Warnung. Gegenmittel sind Löschrecht, Suche und die Klärung mit der oder dem Datenschutzbeauftragten.
- **Veraltete Personenauswahl:** Räume mit ausgewählten Personen nehmen neue Mitarbeitende nicht auf. Der Dialog sagt das vor dem Anlegen.
- **Last durch Abfragen:** Die Abfrage der Zähler muss das Ziel von 100 ms aus `make perf` einhalten.
