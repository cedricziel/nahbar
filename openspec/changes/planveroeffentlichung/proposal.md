# Proposal

## Why

Petra bekommt ihren Plan der Folgewoche bis Donnerstag, und sie muss ihm vertrauen können (S1). Nicole plant den Plan bis dahin als Entwurf und veröffentlicht ihn (S2). Die Grundlage steht: Entwürfe sind für Betreuungskräfte unsichtbar, `POST /schedule/publish` veröffentlicht eine Woche, und Betreuungskräfte sehen nur eigene, veröffentlichte Einsätze. Es fehlen drei Dinge. Nichts erinnert Nicole an den Donnerstag, sodass die Frist nur im Kopf existiert. Die Feld-App sagt nirgends, dass der angezeigte Plan verbindlich ist, und eine Woche ohne veröffentlichten Plan sieht aus wie eine Woche ohne Einsätze. Und die Szenarien, die Entwurf, Sichtbarkeit und Einsatzangaben beschreiben, sind nicht an die Board-Stories gebunden und haben keinen Story-Test.

## What Changes

- **Frist:** Der Plan einer Woche soll spätestens am Donnerstag der Vorwoche veröffentlicht sein. Ab dem Mittwoch davor zeigt die App Zugängen mit Planungsrecht, wie viele Einsätze der Folgewoche in ihrem Umfang noch Entwürfe sind, und erzeugt einen Hinweis. Nach Ablauf der Frist steht dort „überfällig“. Mit der letzten Veröffentlichung entfällt die Erinnerung.
- **Verbindlicher Plan:** Die Feld-App kennzeichnet veröffentlichte Wochen als „Verbindlicher Plan“ mit dem Veröffentlichungszeitpunkt und sagt bei einer Woche ohne veröffentlichten Plan „Plan noch nicht veröffentlicht“, statt eine leere Liste zu zeigen.
- **Szenarien für Bestehendes:** Entwurf unsichtbar, nur eigene Einsätze und die Angaben je Einsatz (Tag, Uhrzeit, Kunde, Adresse, Dauer) werden als Szenarien mit Story-Tests festgehalten. Das Verhalten gibt es bereits.
- Die Erinnerung erscheint als Hinweis (Change `hinweise-in-der-app`).

Nicht-Ziele: Versand von SMS, E-Mail oder PDF (Benachrichtigungskanäle gehören zu S16, ein PDF-Plan per WhatsApp soll gerade entfallen), einstellbare Frist oder Uhrzeit je Mandant, Eskalation an Büro oder Geschäftsführung bei verpasster Frist, ein zweiter Veröffentlichungsschritt mit Freigabe durch eine weitere Person.

## Capabilities

### New Capabilities

- `planveroeffentlichung`: Frist und Erinnerung für den Plan der Folgewoche, Kennzeichnung als verbindlicher Plan und die Sichtbarkeit von Entwurf und veröffentlichtem Plan für Mitarbeitende.

### Modified Capabilities

Keine. Die Szenarien „Plan veröffentlichen“, „Nach Veröffentlichung ändern“, „Veröffentlichung pro Woche“ und „Doppelbelegung“ der Capability `dienstplanung` im Change `mvp-prototyp` bekommen nur Story-Bezüge.

## Impact

- **Backend:** Der Wochenplan liefert Frist, Zahl offener Entwürfe und Veröffentlichungszeitpunkt; die Erinnerung nutzt die Hinweise. Keine Migration außer der aus `hinweise-in-der-app`.
- **Frontend:** Banner in der Wochenansicht des Dienstplans, Label und Leerzustand in der Wochenübersicht der Feld-App.
- **Deployment:** keine Änderung am Hive-Compose-Stack.
- **Datenschutz:** keine neuen personenbezogenen Daten; der Veröffentlichungszeitpunkt ist Teil des Plans.
