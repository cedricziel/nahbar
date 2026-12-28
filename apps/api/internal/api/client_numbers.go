package api

import (
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

// clientNumberFormat is how a tenant's next customer number looks. The
// trigger number_client gives the numbers.
type clientNumberFormat struct {
	Prefix     string `json:"prefix"`
	NextNumber int64  `json:"nextNumber"`
	Digits     int    `json:"digits"`
}

type clientNumberSettings struct {
	clientNumberFormat
	Example string `json:"example"`
}

const (
	maxClientNumberLength = 30 // matches the check on clients.client_number
	maxClientNumberStart  = 999_999_999
	maxClientNumberDigits = 9

	clientNumberTwiceMessage  = "Diese Kundennummer steht mehrfach in der Datei"
	clientNumberFormatMessage = "Die Kundennummer darf höchstens 30 Zeichen lang sein und nur Buchstaben, Ziffern und . / _ - enthalten"
)

var (
	clientNumberPattern       = regexp.MustCompile(`^[\p{L}0-9./_-]*$`)
	clientNumberPrefixPattern = regexp.MustCompile(`^([\p{L}0-9./_-]*[\p{L}./_-])?$`)
)

func validClientNumber(number string) bool {
	return utf8.RuneCountInString(number) <= maxClientNumberLength && clientNumberPattern.MatchString(number)
}

func (f clientNumberFormat) example() string {
	return fmt.Sprintf("%s%0*d", f.Prefix, f.Digits, f.NextNumber)
}

func (s *Server) loadClientNumberFormat(r *http.Request) (clientNumberFormat, error) {
	var f clientNumberFormat
	err := s.q(r).QueryRow(r.Context(), `
		SELECT t.client_number_prefix, greatest(t.client_number_start, n.last_number + 1), t.client_number_digits
		FROM tenants t
		LEFT JOIN client_number_series n ON n.tenant_id=t.id AND n.prefix=t.client_number_prefix
		WHERE t.id=$1`, claimsFrom(r.Context()).TenantID).Scan(&f.Prefix, &f.NextNumber, &f.Digits)
	return f, err
}

func (s *Server) getClientNumbers(w http.ResponseWriter, r *http.Request) {
	f, err := s.loadClientNumberFormat(r)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load customer number settings")
		return
	}
	writeJSON(w, http.StatusOK, clientNumberSettings{f, f.example()})
}

// setClientNumbers changes the format of numbers given from now on.
func (s *Server) setClientNumbers(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	var req clientNumberFormat
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	req.Prefix = strings.TrimSpace(req.Prefix)
	errs, messages := fieldErrors{}, map[string]string{}
	if utf8.RuneCountInString(req.Prefix) > 10 || !clientNumberPrefixPattern.MatchString(req.Prefix) {
		errs.add("prefix", "invalid")
		messages["prefix"] = "Höchstens 10 Zeichen: Buchstaben, Ziffern und . / _ -, am Ende keine Ziffer"
	}
	if req.Digits < 1 || req.Digits > maxClientNumberDigits {
		errs.add("digits", "out_of_range")
		messages["digits"] = "Bitte 1 bis 9 Stellen angeben"
	}
	var last int64
	err := s.q(r).QueryRow(r.Context(), `SELECT last_number FROM client_number_series WHERE tenant_id=$1 AND prefix=$2 FOR UPDATE`,
		c.TenantID, req.Prefix).Scan(&last)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		fail(w, http.StatusInternalServerError, "could not check customer numbers")
		return
	}
	switch {
	case req.NextNumber <= last:
		errs.add("nextNumber", "out_of_range")
		messages["nextNumber"] = fmt.Sprintf("Bereits vergeben, der kleinste mögliche Wert ist %d", last+1)
	case req.NextNumber < 1 || req.NextNumber > max(maxClientNumberStart, last+1):
		errs.add("nextNumber", "out_of_range")
		messages["nextNumber"] = "Bitte eine Zahl von 1 bis 999999999 angeben"
	}
	if len(errs) > 0 {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": "validation failed", "fields": errs, "messages": messages})
		return
	}
	before, err := s.loadClientNumberFormat(r)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load customer number settings")
		return
	}
	if _, err := s.q(r).Exec(r.Context(), `
		UPDATE tenants SET client_number_prefix=$1, client_number_start=least($2, $5), client_number_digits=$3 WHERE id=$4`,
		req.Prefix, req.NextNumber, req.Digits, c.TenantID, maxClientNumberStart); err != nil {
		fail(w, http.StatusInternalServerError, "could not save customer number settings")
		return
	}
	s.audit(r, "update", "client_number_settings", c.TenantID, before, req)
	writeJSON(w, http.StatusOK, clientNumberSettings{req, req.example()})
}
