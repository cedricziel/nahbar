> Verbindlich für Agenten: [`.claude/skills/ui-components/SKILL.md`](../.claude/skills/ui-components/SKILL.md) — eine Implementierung je Komponente mit Varianten, inklusive Tabellen-Standard.

# Auswahlfelder

Verwende in der Flutter-App `SearchSelect<T>`, sobald ein Feld mehr als fünf mögliche Optionen hat. Das gilt auch für datenabhängige Listen und Filter, die bei kleinen Datenbeständen gerade weniger Einträge zeigen.

Feste Auswahlen mit zwei bis fünf Einträgen können beim bisherigen Steuerelement bleiben. Kalenderbezogene Monats- und Wochentagsauswahlen sowie die feste Kanalauswahl behalten ihre spezialisierten Steuerelemente.

Beschrifte jedes Suchfeld. Biete bei optionalen Auswahlen einen passenden Eintrag zum Zurücksetzen an, etwa „Alle Teams“ oder „Kein Kostenträger“. Prüfe das Feld mit Tastatur und bei 320 Pixeln Breite.
