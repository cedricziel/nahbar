# Design

## Kontext

Die App hat heute keinen Push-Versand. Ausgeliefert wird nur die Web-App, die sich zum Startbildschirm hinzufügen lässt. Sie meldet nach 15 Minuten ohne Eingabe ab. Geräte erfasst Nahbar nur, wenn ein Mandant die Gerätefreigabe (`geraetefreigabe`) eingeschaltet hat.

## Entscheidungen

- **Installierte Web-App statt eigener Apps:** Das erreicht die Geräte, auf denen Nahbar heute läuft. Auf dem iPhone gibt es Mitteilungen nur, wenn die App auf dem Startbildschirm liegt.
- **Eigene Anmeldung je Gerät für Mitteilungen:** Sie überdauert die Abmeldung wegen Inaktivität, sonst käme nach 15 Minuten nichts mehr an. Entfernt jemand das Gerät in der Gerätefreigabe, endet sie mit.
- **Kein Text in der Mitteilung:** Räume dürfen alles enthalten, auch Gesundheitsangaben. Die Mitteilung nennt nur, wer in welchem Raum geschrieben hat. Ein Raumname kann einen Kundennamen enthalten, deshalb können Mandanten ihn ausblenden.
- **Ruhezeiten entscheidet der Server** beim Versand, in der Zeitzone des Betriebs. So gelten sie auf allen Geräten gleich. Vorgabe: 20:00 bis 06:00 Uhr und Tage ohne Einsatz. Die Zeiten sind ein Vorschlag und vor der Umsetzung zu bestätigen.
- **Tage ohne Einsatz** gelten nur für Personen, die in den letzten oder nächsten 28 Tagen einen Einsatz haben. Büro und Leitung hätten sonst nie Mitteilungen.
- **Erlaubnis erst bei Bedarf:** Die App fragt bei der ersten Erwähnung, nicht beim ersten Start.
- **Fehlende Zugangsdaten** schalten nur den Versand ab, der Chat läuft weiter.

## Datenschutz und Aufbewahrung

Gerätekennungen werden beim Abmelden von Hand, beim Widerruf des Geräts und beim Sperren des Zugangs gelöscht. Zurückgehaltene Mitteilungen enthalten keinen Text und verfallen nach der Zusammenfassung. Standort- und Rechnungsdaten sind nicht betroffen.

## Deployment (Hive)

Neue Umgebungsvariablen in der Compose-Datei und in `.env`; keine neuen Dienste. Rückweg: Variablen entfernen.

## Risiken

- **Private Geräte:** Mitteilungen erreichen auch private Telefone. Ruhezeiten und die Möglichkeit, Push abzuschalten, begrenzen das; eine betriebliche Regelung bleibt Sache des Mandanten.
- **Verzögerte Zustellung:** Die Zustelldienste garantieren keine Zustellung. Der Chat selbst bleibt die verlässliche Quelle.
