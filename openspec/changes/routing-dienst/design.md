# Design

Messwerte und Entscheidungen ergänzt der Pull Request, der den Dienst baut.

- **Anbindung.** Die API kennt den Dienst über `OSRM_URL`. Leer heißt Schätzung.
- **Verfahren.** MLD mit dem Auto-Profil. Es bereitet schneller auf als CH und genügt für wenige Anfragen am Tag.
- **Datenschutz.** Der Dienst erhält Start- und Zielkoordinaten ohne Namen, speichert nichts und ist nur im Netz des Stacks erreichbar.
- **Hive.** Zwei zusätzliche Dienste und ein Volume. Die API hängt von keinem davon ab.
