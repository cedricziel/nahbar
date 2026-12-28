# Design

## Entscheidungen

- **Anbindung.** Die API kennt den Dienst über `OSRM_URL`. Leer heißt Schätzung.
- **Verfahren.** MLD mit dem Auto-Profil. Es bereitet schneller auf als CH und genügt für wenige Anfragen am Tag. Es zählt die schnellste Route.
- **Drei Dienste, ein Volume.** `osrm-download` lädt die Karte, `osrm-prepare` bereitet sie auf, `osrm` beantwortet Anfragen. Keiner hängt von einem anderen ab, und die API von keinem. Sonst hielte das Laden und Aufbereiten jeden Deploy auf.
- **Umschalten am Ende.** Die Aufbereitung schreibt in ein eigenes Verzeichnis. Erst wenn alle Schritte gelungen sind, zeigt `current` darauf. Bis dahin rechnet `osrm` mit der alten Karte.
- **Aus als Standard.** Die Dienste stehen im Profil `routing`. Der Betreiber schaltet sie nach Prüfung des Speichers ein.
- **Kartenrand.** OSRM versetzt einen Punkt außerhalb der Karte an die nächste bekannte Straße und meldet trotzdem Erfolg. Im Versuch mit der Karte Arnsberg lieferte ein Ziel in Berlin 79,8 km, versetzt um 322 km. Die API verwirft deshalb Routen, bei denen Start oder Ziel mehr als 1 km versetzt sind.
- **Datenschutz.** Der Dienst erhält Koordinaten ohne Namen, speichert nichts und hat keinen veröffentlichten Port. Sein Anfragelog ist abgeschaltet, weil jede Zeile zwei Adressen als Koordinaten enthielte. Auch das API-Log nennt bei Fehlern keine Koordinaten. `osrm-prepare` hat keinen Netzzugang.
- **Version.** `osrm-backend:26.11.0-debian`, mit Digest festgelegt.

## Messung

Karte des Regierungsbezirks Arnsberg, 2 Kerne, 28.12.2026, Rechner mit einer Last von etwa 90:

| Schritt | Dauer | Arbeitsspeicher, höchster Wert |
| --- | --- | --- |
| `osrm-extract` | 444 s | 1.172 MB |
| `osrm-partition` | 162 s | 267 MB |
| `osrm-customize` | 261 s | 221 MB |

Karte 187 MB, aufbereitete Daten 311 MB. Der laufende Dienst belegt damit 222 MB und beantwortet eine Strecke in rund 5 ms.

Die Karte NRW ist 4,7-mal so groß (878 MB). Hochgerechnet braucht die Aufbereitung etwa 5,5 GB Arbeitsspeicher und 1,5 GB für die Daten. Gemessen ist das nicht: Auf dem Entwicklungsrechner war dafür nicht genug Speicher frei.

## Auswirkung auf Hive

Drei zusätzliche Dienste und ein Volume, sobald das Profil aktiv ist. `osrm-download` braucht ausgehenden Zugriff auf `download.geofabrik.de`. Die Schritte stehen in `docs/betrieb/routing-einrichten.md`.
