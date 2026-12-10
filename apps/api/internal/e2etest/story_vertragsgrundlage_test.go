//go:build e2e

package e2etest

import "testing"

// Story tests of the change vertragsgrundlage-auf-rechnung: the contract basis
// (§ 45b, Verhinderungspflege § 39 or Privat) on the Leistungsnachweis and on
// every invoice.

const vertragsgrundlagePending = "change vertragsgrundlage-auf-rechnung is specified, not built"

// Story: leistungsnachweis-vordruck: Kasse und Privat im selben Monat
func TestStoryKasseUndPrivatImSelbenMonat(t *testing.T) {
	pending(t, vertragsgrundlagePending)
}

// Story: vertragsgrundlage-rechnung: Kassenrechnung nach § 45b
func TestStoryKassenrechnungNach45b(t *testing.T) {
	pending(t, vertragsgrundlagePending)
}

// Story: vertragsgrundlage-rechnung: Kassenrechnung über Verhinderungspflege
func TestStoryKassenrechnungVerhinderungspflege(t *testing.T) {
	pending(t, vertragsgrundlagePending)
}

// Story: vertragsgrundlage-rechnung: Privatrechnung
func TestStoryPrivatrechnungVertragsgrundlage(t *testing.T) {
	pending(t, vertragsgrundlagePending)
}

// Story: vertragsgrundlage-rechnung: Festgeschriebene Rechnung bleibt
func TestStoryFestgeschriebeneRechnungOhneVertragsgrundlage(t *testing.T) {
	pending(t, vertragsgrundlagePending)
}
