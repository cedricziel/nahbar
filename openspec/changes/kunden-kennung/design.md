## Decisions

- Die Kennung ist Freitext bis 100 Zeichen, ohne Pflicht und ohne Eindeutigkeit.
- Datenschutz: Freitext kann Personenbezug haben, und keine Aufbewahrungspflicht deckt ihn. Er wird deshalb wie die Notizen schon beim Archivieren geleert, auch im Änderungsverlauf. Der eigene Zugang des Kunden erhält die Kennung nicht. Standort- und Rechnungsdaten sind nicht betroffen.
- Deployment: keine Änderung am Hive-Compose-Stack. Die Migration ist additiv. API vor App ausrollen.
