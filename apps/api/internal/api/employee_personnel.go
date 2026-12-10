package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// EmergencyContact is whom to call when something happens to the employee.
type EmergencyContact struct {
	Name     string `json:"name"`
	Relation string `json:"relation"`
	Phone    string `json:"phone"`
}

// Personnel is the personnel record of an employee: what the personnel form asks.
// It lives in its own table and only reaches callers with personalakte.lesen. It
// never enters the audit log, the change history, a webhook, the assistant or an
// MCP tool.
type Personnel struct {
	BirthName               string           `json:"birthName"`
	Gender                  string           `json:"gender"`
	MaritalStatus           string           `json:"maritalStatus"`
	BirthDate               string           `json:"birthDate"`
	BirthPlace              string           `json:"birthPlace"`
	Nationality             string           `json:"nationality"`
	Street                  string           `json:"street"`
	Zip                     string           `json:"zip"`
	City                    string           `json:"city"`
	PrivatePhone            string           `json:"privatePhone"`
	PrivateEmail            string           `json:"privateEmail"`
	EmergencyContact        EmergencyContact `json:"emergencyContact"`
	SeverelyDisabled        bool             `json:"severelyDisabled"`
	DisabilityDegree        *int             `json:"disabilityDegree"`
	PreviouslyEmployed      bool             `json:"previouslyEmployed"`
	PreviousEmploymentUntil string           `json:"previousEmploymentUntil"`
	HealthInsurance         string           `json:"healthInsurance"`
	SocialSecurityNumber    string           `json:"socialSecurityNumber"`
	TaxID                   string           `json:"taxId"`
	IBAN                    string           `json:"iban"`
	AccountHolder           string           `json:"accountHolder"`
	OtherMinijob            bool             `json:"otherMinijob"`
	PensionInsuranceWaiver  bool             `json:"pensionInsuranceWaiver"`
}

const maxPersonnelTextRunes = 200

var (
	personnelGenders  = []string{"", "weiblich", "maennlich", "divers", "ohne_angabe"}
	personnelStatuses = []string{"", "ledig", "verheiratet", "eingetragene_partnerschaft", "geschieden", "verwitwet", "ohne_angabe"}
)

// normalize trims the text fields and writes the identifiers the way they are stored.
func (p *Personnel) normalize() {
	for _, v := range []*string{&p.BirthName, &p.BirthPlace, &p.Nationality, &p.Street, &p.Zip, &p.City, &p.PrivatePhone,
		&p.PrivateEmail, &p.HealthInsurance, &p.AccountHolder, &p.EmergencyContact.Name, &p.EmergencyContact.Relation,
		&p.EmergencyContact.Phone} {
		*v = strings.TrimSpace(*v)
	}
	p.SocialSecurityNumber = normalizeSocialSecurityNumber(p.SocialSecurityNumber)
	p.TaxID = normalizeTaxID(p.TaxID)
	p.IBAN = normalizeIBAN(p.IBAN)
}

// validate names each refused field as "personnel.<field>". Every field is optional.
func (p Personnel) validate() fieldErrors {
	errs := fieldErrors{}
	errs.ensure(slices.Contains(personnelGenders, p.Gender), "personnel.gender", "invalid")
	errs.ensure(slices.Contains(personnelStatuses, p.MaritalStatus), "personnel.maritalStatus", "invalid")
	errs.optionalDate("personnel.birthDate", p.BirthDate)
	errs.optionalDate("personnel.previousEmploymentUntil", p.PreviousEmploymentUntil)
	errs.zip("personnel.zip", p.Zip)
	errs.email("personnel.privateEmail", p.PrivateEmail)
	errs.ensure(p.SocialSecurityNumber == "" || validSocialSecurityNumber(p.SocialSecurityNumber), "personnel.socialSecurityNumber", "invalid")
	errs.ensure(p.TaxID == "" || validTaxID(p.TaxID), "personnel.taxId", "invalid")
	errs.ensure(p.IBAN == "" || validIBAN(p.IBAN), "personnel.iban", "invalid")
	if p.DisabilityDegree != nil {
		errs.ensure(p.SeverelyDisabled && validDisabilityDegree(*p.DisabilityDegree), "personnel.disabilityDegree", "invalid")
	}
	for field, v := range map[string]string{
		"birthName": p.BirthName, "birthPlace": p.BirthPlace, "nationality": p.Nationality, "street": p.Street,
		"city": p.City, "privatePhone": p.PrivatePhone, "privateEmail": p.PrivateEmail, "healthInsurance": p.HealthInsurance,
		"accountHolder": p.AccountHolder, "emergencyContact.name": p.EmergencyContact.Name,
		"emergencyContact.relation": p.EmergencyContact.Relation, "emergencyContact.phone": p.EmergencyContact.Phone,
	} {
		errs.ensure(utf8.RuneCountInString(v) <= maxPersonnelTextRunes, "personnel."+field, "out_of_range")
	}
	return errs
}

// changedFields lists the JSON names of the fields in which a and b differ, never their values.
func (p Personnel) changedFields(other Personnel) []string {
	var out []string
	a, b := personnelFields(p), personnelFields(other)
	for name, v := range a {
		if string(v) != string(b[name]) {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}

func personnelFields(p Personnel) map[string]json.RawMessage {
	raw, _ := json.Marshal(p)
	fields := map[string]json.RawMessage{}
	_ = json.Unmarshal(raw, &fields)
	return fields
}

// mayReadPersonnel reports whether the caller sees the personnel record.
func mayReadPersonnel(r *http.Request) bool {
	return can(claimsFrom(r.Context()), "personalakte.lesen")
}

// loadPersonnel reads the records of the given employees; an employee without a
// record gets an empty one. Callers without personalakte.lesen get nothing.
func (s *Server) loadPersonnel(ctx context.Context, q Querier, c *Caller, ids []string) (map[string]*Personnel, error) {
	if !can(c, "personalakte.lesen") {
		return map[string]*Personnel{}, nil
	}
	return readPersonnel(ctx, q, c.TenantID, ids)
}

// readPersonnel reads the records without asking for a right: the caller checked it.
func readPersonnel(ctx context.Context, q Querier, tenantID string, ids []string) (map[string]*Personnel, error) {
	out := map[string]*Personnel{}
	if len(ids) == 0 {
		return out, nil
	}
	for _, id := range ids {
		out[id] = &Personnel{}
	}
	rows, err := q.Query(ctx, `
		SELECT employee_id::text, birth_name, gender, marital_status, birth_date, birth_place, nationality, street, zip, city,
		       private_phone, private_email, emergency_contact, severely_disabled, disability_degree::int,
		       previously_employed, previous_employment_until, health_insurance, social_security_number, tax_id, iban,
		       account_holder, other_minijob, pension_insurance_waiver
		FROM employee_personnel WHERE tenant_id=$1 AND employee_id = ANY($2::uuid[])`, tenantID, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var p Personnel
		var birth, until *time.Time
		var contact []byte
		if err := rows.Scan(&id, &p.BirthName, &p.Gender, &p.MaritalStatus, &birth, &p.BirthPlace, &p.Nationality, &p.Street,
			&p.Zip, &p.City, &p.PrivatePhone, &p.PrivateEmail, &contact, &p.SeverelyDisabled, &p.DisabilityDegree,
			&p.PreviouslyEmployed, &until, &p.HealthInsurance, &p.SocialSecurityNumber, &p.TaxID, &p.IBAN,
			&p.AccountHolder, &p.OtherMinijob, &p.PensionInsuranceWaiver); err != nil {
			return nil, err
		}
		if birth != nil {
			p.BirthDate = birth.Format(dayLayout)
		}
		if until != nil {
			p.PreviousEmploymentUntil = until.Format(dayLayout)
		}
		_ = json.Unmarshal(contact, &p.EmergencyContact)
		out[id] = &p
	}
	return out, rows.Err()
}

// attachPersonnel sets the personnel block of the employees the caller may see it of.
func (s *Server) attachPersonnel(r *http.Request, items []Employee) error {
	if !mayReadPersonnel(r) {
		return nil
	}
	ids := make([]string, len(items))
	for i := range items {
		ids[i] = items[i].ID
	}
	records, err := s.loadPersonnel(r.Context(), s.q(r), claimsFrom(r.Context()), ids)
	if err != nil {
		return err
	}
	for i := range items {
		items[i].Personnel = records[items[i].ID]
	}
	return nil
}

// personnelPatch is the personnel block of a request applied on top of the stored
// record: a field that is not sent stays as it is.
func personnelPatch(stored Personnel, raw json.RawMessage) (Personnel, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	merged := stored
	err := dec.Decode(&merged)
	return merged, err
}

// hasPersonnelBlock reports whether the request carries a personnel block.
func hasPersonnelBlock(raw json.RawMessage) bool {
	t := bytes.TrimSpace(raw)
	return len(t) > 0 && string(t) != "null"
}

// savePersonnel writes the record of an employee. Minijob-only answers are kept
// false for everybody else. The audit event names the changed fields, never a value.
func (s *Server) savePersonnel(r *http.Request, employeeID string, minijob bool, before, after Personnel) error {
	c := claimsFrom(r.Context())
	if !minijob {
		after.OtherMinijob, after.PensionInsuranceWaiver = false, false
	}
	contact, _ := json.Marshal(after.EmergencyContact)
	if _, err := s.q(r).Exec(r.Context(), `
		INSERT INTO employee_personnel (tenant_id, employee_id, birth_name, gender, marital_status, birth_date, birth_place,
			nationality, street, zip, city, private_phone, private_email, emergency_contact, severely_disabled,
			disability_degree, previously_employed, previous_employment_until, health_insurance, social_security_number,
			tax_id, iban, account_holder, other_minijob, pension_insurance_waiver)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25)
		ON CONFLICT (employee_id) DO UPDATE SET birth_name=EXCLUDED.birth_name, gender=EXCLUDED.gender,
			marital_status=EXCLUDED.marital_status, birth_date=EXCLUDED.birth_date, birth_place=EXCLUDED.birth_place,
			nationality=EXCLUDED.nationality, street=EXCLUDED.street, zip=EXCLUDED.zip, city=EXCLUDED.city,
			private_phone=EXCLUDED.private_phone, private_email=EXCLUDED.private_email,
			emergency_contact=EXCLUDED.emergency_contact, severely_disabled=EXCLUDED.severely_disabled,
			disability_degree=EXCLUDED.disability_degree, previously_employed=EXCLUDED.previously_employed,
			previous_employment_until=EXCLUDED.previous_employment_until, health_insurance=EXCLUDED.health_insurance,
			social_security_number=EXCLUDED.social_security_number, tax_id=EXCLUDED.tax_id, iban=EXCLUDED.iban,
			account_holder=EXCLUDED.account_holder, other_minijob=EXCLUDED.other_minijob,
			pension_insurance_waiver=EXCLUDED.pension_insurance_waiver, updated_at=now()`,
		c.TenantID, employeeID, after.BirthName, after.Gender, after.MaritalStatus, nilIfEmpty(after.BirthDate),
		after.BirthPlace, after.Nationality, after.Street, after.Zip, after.City, after.PrivatePhone, after.PrivateEmail,
		string(contact), after.SeverelyDisabled, after.DisabilityDegree, after.PreviouslyEmployed,
		nilIfEmpty(after.PreviousEmploymentUntil), after.HealthInsurance, after.SocialSecurityNumber, after.TaxID,
		after.IBAN, after.AccountHolder, after.OtherMinijob, after.PensionInsuranceWaiver); err != nil {
		return err
	}
	if fields := before.changedFields(after); len(fields) > 0 {
		s.audit(r, "update", "employee_personnel", employeeID, nil, map[string]any{"fields": fields})
	}
	return nil
}

// refusePersonnelWrite answers 403 when the request changes personnel data without
// the right to; it reports whether it answered.
func refusePersonnelWrite(w http.ResponseWriter, r *http.Request, raw json.RawMessage) bool {
	if hasPersonnelBlock(raw) && !can(claimsFrom(r.Context()), "personalakte.bearbeiten") {
		fail(w, http.StatusForbidden, "not allowed for this role")
		return true
	}
	return false
}

// preparedPersonnel is the personnel record a request would store, or nil when
// the request has no personnel block.
type preparedPersonnel struct{ before, after Personnel }

// preparePersonnel applies the block of the request on the stored record and
// validates it. A malformed block is a 400, an invalid field a validation error.
func preparePersonnel(raw json.RawMessage, stored Personnel) (*preparedPersonnel, fieldErrors, error) {
	if !hasPersonnelBlock(raw) {
		return nil, nil, nil
	}
	merged, err := personnelPatch(stored, raw)
	if err != nil {
		return nil, nil, err
	}
	merged.normalize()
	return &preparedPersonnel{before: stored, after: merged}, merged.validate(), nil
}
