# Routing auf Hive einrichten

Mit dieser Anleitung berechnet Nahbar Fahrtstrecken auf der Straße statt mit Luftlinie mal Umwegfaktor. Der Dienst läuft nur im Netz des Stacks. Einrichten darf ihn, wer den Stack auf Hive verwaltet, nach Freigabe durch den Betreiber.

## Vorher prüfen

| Bedarf | Karte Arnsberg, gemessen | Karte NRW, geschätzt |
| --- | --- | --- |
| Download | 187 MB | 878 MB (Dateigröße bei Geofabrik) |
| Arbeitsspeicher beim Aufbereiten, höchster Wert | 1,2 GB | 5,5 GB |
| Aufbereitete Daten | 311 MB | 1,5 GB |
| Arbeitsspeicher im laufenden Betrieb | 0,2 GB | 1 GB |
| Platz während einer Erneuerung (alte Daten, neue Daten, Download) | 0,8 GB | 4 GB |
| Dauer der Aufbereitung mit 2 Kernen auf einem stark ausgelasteten Rechner | 14 Minuten | gut 1 Stunde |

Die Werte für NRW sind mit dem Größenverhältnis der Karten (4,7) hochgerechnet, nicht gemessen. Hive braucht für die Aufbereitung 8 GB freien Arbeitsspeicher. Ist weniger frei, nimm zuerst eine kleinere Karte (siehe [Kartenbereich](#kartenbereich)).

```bash
free -g                                  # Spalte „available“: mindestens 8
df -h /mnt/.ix-apps                      # mindestens 5 GB frei
```

## Einrichten

1. Ergänze in der Konfiguration der App `matthias` die Dienste `osrm-download`, `osrm-prepare` und `osrm` sowie das Volume `osrm-map` aus `deploy/hive/docker-compose.yml`. Lass die Zeilen `profiles: [routing]` weg, wenn TrueNAS keine Profile setzt. Mit einer `.env` genügt `COMPOSE_PROFILES=routing`.
2. Lass `OSRM_URL` noch leer und deploye die App. Nahbar läuft dabei wie bisher weiter.
3. Warte, bis die Karte bereit ist:

   ```bash
   dc logs -f osrm-download osrm-prepare    # „map downloaded“, später „map ready: data-…“
   dc logs osrm | tail -1                   # „running and waiting for requests“
   ```

4. Prüfe eine Strecke zwischen zwei öffentlichen Orten, hier zwei Bahnhöfen:

   ```bash
   dc exec api wget -qO- 'http://osrm:5000/route/v1/driving/7.0136,51.4513;6.7944,51.2200?overview=false'
   ```

   Erwartet: `"code":"Ok"` und bei beiden `waypoints` eine `distance` unter 1000.
5. Setze `OSRM_URL=http://osrm:5000` und deploye die App erneut.
6. Prüfe die nächste automatisch ermittelte Fahrt. Ihre Herkunft ist „Routing“ statt „Schätzung“.

Bereits berechnete Fahrten ändern sich nicht von selbst. Offene Fahrten berechnest du mit `/app/positions` neu, zuerst als Probelauf (Betriebshandbuch, „Positionen im Bestand nachtragen“).

## Betrieb

- **Karte erneuern:** geschieht von selbst, sobald die Karte älter als `OSRM_MAP_MAX_AGE_DAYS` ist (Standard 30 Tage). Sofort: `dc exec osrm-download rm -f fresh failed`, dann `dc restart osrm-download`.
- **Erneuerung scheitert:** Die bisherige Karte bleibt in Gebrauch. Einen gescheiterten Download versucht der Dienst nach einer Stunde erneut, eine gescheiterte Aufbereitung nach einem Tag. Endet `osrm-extract` mit `Killed`, reicht `OSRM_PREPARE_MEMORY` nicht.
- **Umschalten:** Mit einer neuen Karte startet `osrm` neu. In diesen Sekunden rechnet Nahbar mit der gekennzeichneten Schätzung.
- **Ausfall:** Check-in und Check-out funktionieren weiter. Die Fahrt trägt die Schätzung, und das API-Log nennt `no route, the distance is an estimate` ohne Koordinaten.
- **Sicherung:** Das Volume `osrm-map` braucht keine. Die Karte lässt sich jederzeit neu laden.
- **Version anheben:** Tag und Digest des Images in `docker-compose.yml` ändern. Danach die Karte neu aufbereiten, weil das Datenformat von der Version abhängt.

## Kartenbereich

`OSRM_MAP_URL` wählt die Karte, Standard ist Nordrhein-Westfalen. Zum Ausprobieren eignet sich der Regierungsbezirk Arnsberg:

```
OSRM_MAP_URL=https://download.geofabrik.de/europe/germany/nordrhein-westfalen/arnsberg-regbez-latest.osm.pbf
```

Die Quelle muss neben der Karte eine Datei mit der Endung `.md5` anbieten.

Liegt ein Ziel außerhalb der Karte, verwirft Nahbar die Route und speichert die gekennzeichnete Schätzung. Zwischen zwei Orten in NRW, deren schnellste Strecke durch ein Nachbarland führt, kennt die Karte nur den Weg innerhalb von NRW; die Strecke kann dann zu lang sein. Kommt das vor, wähle eine größere Karte.

## Zurückbauen

1. Leere `OSRM_URL` und deploye die App. Neue Fahrten tragen wieder die Schätzung.
2. Entferne die drei Dienste aus der App-Konfiguration und danach das Volume `ix-matthias_osrm-map`.
