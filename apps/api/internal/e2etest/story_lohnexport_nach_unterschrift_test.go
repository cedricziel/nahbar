//go:build e2e

package e2etest

import "testing"

// Story tests of the change lohnexport-nach-unterschrift: the payroll export
// holds only travel statements the employee has signed.

// Story: fahrtkosten-unterschrift: Nach der Unterschrift im Export
func TestStoryNachDerUnterschriftImExport(t *testing.T) {
	pending(t, "change lohnexport-nach-unterschrift is specified, not built")
}
