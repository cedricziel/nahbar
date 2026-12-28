package api

import (
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
)

func importPayerType(value string) (key, reason string) {
	labels := make([]string, 0, len(payerTypes))
	for _, known := range payerTypes {
		if normalizedHeader(value) == normalizedHeader(known.label) {
			return known.key, ""
		}
		labels = append(labels, known.label)
	}
	return "", "Unbekannte Art. Erlaubt sind: " + strings.Join(labels, ", ")
}

// storedPayers holds the tenant's payers by IK number and normalised name,
// loaded once per file. Inactive ones are included: an import must not create a
// second one beside them.
type storedPayers struct{ byIK, byName map[string][]PayerDetail }

func (s *Server) loadStoredPayers(r *http.Request) (storedPayers, error) {
	stored := storedPayers{map[string][]PayerDetail{}, map[string][]PayerDetail{}}
	rows, err := s.q(r).Query(r.Context(), payerDetailSelect+` WHERE tenant_id=$1 ORDER BY name, id`,
		claimsFrom(r.Context()).TenantID)
	if err != nil {
		return stored, err
	}
	defer rows.Close()
	for rows.Next() {
		payer, err := scanPayerDetail(rows)
		if err != nil {
			return stored, err
		}
		name := normalizedHeader(payer.Name)
		stored.byName[name] = append(stored.byName[name], payer)
		if payer.IKNumber != "" {
			stored.byIK[payer.IKNumber] = append(stored.byIK[payer.IKNumber], payer)
		}
	}
	return stored, rows.Err()
}

// match finds the payer a row means: by IK number, else by name when the row or
// the stored payer has no IK number. Without one it returns a new payer.
func (stored storedPayers) match(name, ik string) (payer PayerDetail, reason string) {
	matches := stored.byIK[ik]
	if len(matches) == 0 {
		for _, payer := range stored.byName[normalizedHeader(name)] {
			if ik == "" || payer.IKNumber == "" {
				matches = append(matches, payer)
			}
		}
	}
	switch len(matches) {
	case 0:
		return newPayerDetail(), ""
	case 1:
		return matches[0], ""
	}
	return newPayerDetail(), "Kostenträger nicht eindeutig"
}

func (p *importPlan) planPayer(r *http.Request, row importRow) error {
	issue := func(field, reason string) {
		p.addIssue(row.Number, p.kind.column(p.mapping, field), reason)
	}
	name, ik := row.get("name"), strings.ReplaceAll(row.get("ikNumber"), " ", "")
	before, reason := newPayerDetail(), ""
	if name != "" {
		before, reason = p.storedPayers.match(name, ik)
	}
	if reason != "" {
		issue("name", reason)
	}
	payer := before
	payer.Budgets = maps.Clone(before.Budgets)
	payer.Contacts = slices.Clone(before.Contacts)

	// An empty cell never overwrites what is stored.
	for _, field := range []struct {
		to   *string
		from string
	}{{&payer.Name, name}, {&payer.IKNumber, ik}, {&payer.Street, row.get("street")}, {&payer.Zip, row.get("zip")},
		{&payer.City, row.get("city")}, {&payer.Phone, row.get("phone")}, {&payer.Email, row.get("email")}} {
		if field.from != "" {
			*field.to = field.from
		}
	}
	if value := row.get("type"); value == "" {
		issue("type", "Pflichtfeld")
	} else if payer.Type, reason = importPayerType(value); reason != "" {
		issue("type", reason)
	}
	switch normalizedHeader(row.get("dispatch")) {
	case "":
	case "email", "mail":
		payer.setDispatch(dispatchEmail)
	case "post", "brief":
		payer.setDispatch(dispatchPost)
	default:
		issue("dispatch", "Unbekannter Versandweg. Erlaubt sind: E-Mail, Post")
	}
	if contact := row.get("contact"); contact != "" {
		payer.setMainContact(contact)
	}
	payer.presetBudgets()

	errs, err := p.s.payerErrors(r, payer, before, nil)
	if err != nil {
		return err
	}
	delete(errs, "type") // reported above
	p.addFieldIssues(row.Number, errs)
	if payer.Name != "" {
		if first := p.samePlannedPayer(row.Number, payer); first > 0 {
			issue("name", fmt.Sprintf("Kostenträger steht schon in Zeile %d", first))
		}
	}

	status := "wird angelegt"
	if payer.ID != "" {
		status = "wird aktualisiert"
		if !payer.Active {
			status += ", bleibt inaktiv"
		}
	}
	contact := ""
	for _, c := range payer.Contacts {
		if c.Main {
			contact = c.Name
		}
	}
	p.keepPreview(map[string]string{
		"Status": status, "Name": payer.Name, "Art": row.get("type"), "IK-Nummer": payer.IKNumber,
		"Straße": payer.Street, "PLZ": payer.Zip, "Ort": payer.City, "Telefon": payer.Phone,
		"E-Mail für Rechnungen": payer.Email, "Versandweg": row.get("dispatch"), "Ansprechpartner": contact,
	})
	p.plannedPayers = append(p.plannedPayers, payer)
	return nil
}

// samePlannedPayer returns the first row that means the same payer, or 0, and
// remembers this row for the ones that follow. Rows with different IK numbers
// may share a name.
func (p *importPlan) samePlannedPayer(row int, payer PayerDetail) int {
	name := normalizedHeader(payer.Name)
	keys, lookup := []string{"name " + name}, "name "+name
	if payer.IKNumber == "" {
		keys = append(keys, "name without IK "+name)
	} else {
		keys, lookup = append(keys, "IK "+payer.IKNumber), "name without IK "+name
	}
	if payer.ID != "" {
		keys = append(keys, "ID "+payer.ID)
	}
	first := 0
	for _, key := range append([]string{lookup}, keys[1:]...) {
		if other := p.payerRows[key]; other > 0 && (first == 0 || other < first) {
			first = other
		}
	}
	for _, key := range keys {
		if p.payerRows[key] == 0 {
			p.payerRows[key] = row
		}
	}
	return first
}

// setDispatch sets the way of every invoice that goes to the payer itself.
// Offices that receive a budget's invoice keep the way chosen for them.
func (p *PayerDetail) setDispatch(dispatch string) {
	for budget, choice := range p.Budgets {
		if choice.Payment != paidByOther {
			choice.Dispatch = dispatch
			p.Budgets[budget] = choice
		}
	}
}

// setMainContact makes the named person the main contact and keeps the former
// one as a further contact.
func (p *PayerDetail) setMainContact(name string) {
	found := false
	for i := range p.Contacts {
		p.Contacts[i].Main = !found && strings.EqualFold(p.Contacts[i].Name, name)
		found = found || p.Contacts[i].Main
	}
	if !found {
		p.Contacts = append([]PayerContact{{Name: name, Main: true}}, p.Contacts...)
	}
}

func (s *Server) commitImportedPayers(r *http.Request, payers []PayerDetail) (updated int, err error) {
	for _, payer := range payers {
		if _, err := s.storePayer(r, payer); err != nil {
			return updated, err
		}
		if payer.ID != "" {
			updated++
		}
	}
	return updated, nil
}
