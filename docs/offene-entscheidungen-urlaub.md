# Offene Entscheidungen zum Urlaub

Zwei Szenarien der Spezifikation sind nicht gebaut, weil sie eine Fachregel
voraussetzen, die Matthias festlegen muss. Beide hängen am Urlaubskonto eines
Mitarbeiters (`vacation_days`, `vacation_carryover`, genehmigte Tage).

## Urlaubsplanung: Übertrag verfällt

> **WHEN** der konfigurierte Übertragungszeitraum endet und Resturlaub aus dem
> Vorjahr nicht genommen wurde **THEN** markiert das System den verfallenden
> Übertrag und zeigt ihn getrennt an.

**Stand:** Der Übertrag ist eine einzelne Zahl am Mitarbeiter. Es gibt keinen
Übertragungszeitraum, kein Verfallsdatum und keine Trennung zwischen übertragenen
und eigenen Tagen. Der Restanspruch ist Anspruch plus Übertrag minus genehmigte
Tage.

**Zu entscheiden:**

1. Bis wann kann der Übertrag genommen werden (Stichtag, üblich 31. März)? Gilt
   derselbe Stichtag für alle Mandanten oder stellt ihn jeder Mandant ein?
2. Werden übertragene Tage zuerst verbraucht? Davon hängt ab, wie viel am
   Stichtag verfällt.
3. Was verfällt, wenn der Mitarbeiter am Stichtag Urlaub beantragt, aber noch
   nicht genehmigt hat?
4. Wie zeigt die Oberfläche den Verfall: als eigene Zeile „verfällt am …“ im
   Urlaubskonto, als Hinweis im Dashboard oder beides?
5. Mindert der verfallene Übertrag den Restanspruch ab dem Stichtag?

**Vorschlag:** Stichtag je Mandant einstellbar (Standard 31. März), übertragene
Tage zuerst verbrauchen, offene Anträge reservieren Tage wie bisher, der Verfall
mindert den Restanspruch am Stichtag, die Oberfläche zeigt „davon N Tage Übertrag,
verfallen am …“ im Urlaubskonto.

## Mitarbeiterverwaltung: Unterjähriger Eintritt

> **WHEN** ein Mitarbeiter am 1. Juli eintritt **THEN** wird der Jahresanspruch
> anteilig für die verbleibenden Monate berechnet.

**Stand:** Nur die Soll-Stunden werden anteilig nach Arbeitstagen berechnet. Der
Urlaubsanspruch ist der volle Jahreswert, egal wann der Mitarbeiter eintritt. Der
Anspruch steht außerdem an mehreren Stellen (Urlaubskonto, Prüfung eines Antrags
auf genügend Resttage, Mitarbeiterliste), die alle dieselbe Regel brauchen.

**Zu entscheiden:**

1. Wie wird der Anteil gerundet? Das Bundesurlaubsgesetz (§ 5) rundet Bruchteile
   ab einem halben Tag auf, kleinere bleiben stehen; viele Verträge runden
   immer auf halbe Tage.
2. Wie zählt ein Eintritt mitten im Monat: ab dem Folgemonat, ab dem Eintrittstag
   nach Tagen oder der Eintrittsmonat voll?
3. Gilt dasselbe für den Austritt im Laufe des Jahres?
4. Gilt die Regel für den vertraglichen Mehrurlaub oder nur für den gesetzlichen?

**Vorschlag:** ein Zwölftel je voll beschäftigtem Monat (Eintritt am 1. zählt voll,
sonst ab dem Folgemonat), Rundung nach § 5 BUrlG auf ganze Tage ab 0,5, Austritt
spiegelbildlich, dieselbe Regel für Gesetzes- und Mehrurlaub. Für den 1. Juli
ergibt das sechs Zwölftel, bei 30 Tagen also 15 Tage.
