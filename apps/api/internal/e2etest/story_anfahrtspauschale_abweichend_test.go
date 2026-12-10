//go:build e2e

package e2etest

import "testing"

// Story tests of the change anfahrtspauschale-abweichend: a client-specific
// amount for the Anfahrtspauschale that beats the catalog price.

const anfahrtAbweichendPending = "change anfahrtspauschale-abweichend is specified, not built"

// Story: anfahrtspauschale: Zweiter Kunde im Haushalt zahlt den vereinbarten Betrag
func TestStoryAbweichendZweiterKundeImHaushaltZahltDenVereinbartenBetrag(t *testing.T) {
	pending(t, anfahrtAbweichendPending)
}

// Story: anfahrtspauschale: Vereinbarung über 0,00 € ohne Position
func TestStoryAbweichendVereinbarungUeber000EuroOhnePosition(t *testing.T) {
	pending(t, anfahrtAbweichendPending)
}

// Story: anfahrtspauschale: Vereinbarung ab Monatsmitte
func TestStoryAbweichendVereinbarungAbMonatsmitte(t *testing.T) {
	pending(t, anfahrtAbweichendPending)
}

// Story: anfahrtspauschale: Vereinbarung endet
func TestStoryAbweichendVereinbarungEndet(t *testing.T) {
	pending(t, anfahrtAbweichendPending)
}

// Story: anfahrtspauschale: Katalogpreis ändert die Vereinbarung nicht
func TestStoryAbweichendKatalogpreisAendertDieVereinbarungNicht(t *testing.T) {
	pending(t, anfahrtAbweichendPending)
}

// Story: anfahrtspauschale: Vereinbarung bei Doppelbesetzung und Ausfall
func TestStoryAbweichendVereinbarungBeiDoppelbesetzungUndAusfall(t *testing.T) {
	pending(t, anfahrtAbweichendPending)
}

// Story: anfahrtspauschale: Ausgestellte Rechnung bleibt
func TestStoryAbweichendAusgestellteRechnungBleibt(t *testing.T) {
	pending(t, anfahrtAbweichendPending)
}

// Story: anfahrtspauschale: Überschneidende Vereinbarung
func TestStoryAbweichendUeberschneidendeVereinbarung(t *testing.T) {
	pending(t, anfahrtAbweichendPending)
}

// Story: anfahrtspauschale: Budget zählt den vereinbarten Betrag
func TestStoryAbweichendBudgetZaehltDenVereinbartenBetrag(t *testing.T) {
	pending(t, anfahrtAbweichendPending)
}

// Story: anfahrtspauschale: Vereinbarung im PDF und im Leistungsnachweis
func TestStoryAbweichendVereinbarungImPDFUndImLeistungsnachweis(t *testing.T) {
	pending(t, anfahrtAbweichendPending)
}

// Story: anfahrtspauschale: Teamleitung darf keine Vereinbarung festlegen
func TestStoryAbweichendTeamleitungDarfKeineVereinbarungFestlegen(t *testing.T) {
	pending(t, anfahrtAbweichendPending)
}

// Story: anfahrtspauschale: Änderung steht in der Historie
func TestStoryAbweichendAenderungStehtInDerHistorie(t *testing.T) {
	pending(t, anfahrtAbweichendPending)
}
