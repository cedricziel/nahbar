// Package seed fills a fresh database with a realistic demo dataset. It is
// idempotent: if the demo tenants already exist, it only backfills demo data
// added since they were seeded.
package seed

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"matthias/api/internal/auth"
	"matthias/api/internal/db"
)

type tenantSpec struct {
	Name, Slug, Street, Zip, City string
	OfficeAddress                 string
	Lat, Lng                      float64
	TaxID, IK                     string
	IBAN, BIC, BankName           string
}

type employee struct {
	ID, First, Last, Team, Home string
	Lat, Lng                    float64
	Weekly                      float64
}

type client struct {
	ID, First, Last, Billing, PayerID string
	Lat, Lng                          float64
}

type assignment struct {
	ID, ClientID, EmployeeID, ServiceID, StartTime, EndTime string
	Weekday                                                 int
	Price                                                   int
	// IntervalWeeks is 1 for a weekly series; every second week it runs in the
	// weeks of Anchor, a Monday, and every other one after it.
	IntervalWeeks int
	Anchor        time.Time
}

var specs = []tenantSpec{
	{
		Name: "Nahbar Düsseldorf", Slug: "nahbar-duesseldorf", Street: "Bilker Allee 12",
		Zip: "40217", City: "Düsseldorf", OfficeAddress: "Bilker Allee 12, 40217 Düsseldorf",
		Lat: 51.2194, Lng: 6.7780, TaxID: "106/5817/3901", IK: "510321234",
		IBAN: "DE89370400440532013000", BIC: "COBADEFFXXX", BankName: "Commerzbank Köln",
	},
	{
		Name: "Nahbar Essen", Slug: "nahbar-essen", Street: "Rüttenscheider Straße 88",
		Zip: "45130", City: "Essen", OfficeAddress: "Rüttenscheider Straße 88, 45130 Essen",
		Lat: 51.4393, Lng: 7.0110, TaxID: "111/5822/4402", IK: "510321235",
		IBAN: "DE02120300000000202051", BIC: "BYLADEM1001", BankName: "Deutsche Kreditbank Berlin",
	},
	{
		Name: "Nahbar Münster", Slug: "nahbar-muenster", Street: "Hafenweg 22",
		Zip: "48155", City: "Münster", OfficeAddress: "Hafenweg 22, 48155 Münster",
		Lat: 51.9580, Lng: 7.6360, TaxID: "337/5901/2203", IK: "510321236",
		IBAN: "DE02500105170137075030", BIC: "INGDDEFFXXX", BankName: "ING-DiBa Frankfurt",
	},
}

var firstNames = []string{
	"Anna", "Maria", "Ursula", "Klaus", "Jürgen", "Monika", "Gisela", "Helga",
	"Werner", "Karl", "Ingrid", "Renate", "Peter", "Wolfgang", "Brigitte", "Erika",
	"Dieter", "Manfred", "Ute", "Christa", "Günter", "Heinz", "Helmut", "Andrea",
	"Susanne", "Thomas", "Sabine", "Michael", "Petra", "Frank", "Birgit", "Rainer",
	"Karin", "Stefan", "Anja", "Bernd", "Claudia", "Andreas", "Silke", "Martin",
}

var lastNames = []string{
	"Müller", "Schmidt", "Schneider", "Fischer", "Weber", "Meyer", "Wagner", "Becker",
	"Schulz", "Hoffmann", "Schäfer", "Koch", "Bauer", "Richter", "Klein", "Wolf",
	"Schröder", "Neumann", "Schwarz", "Zimmermann", "Braun", "Krüger", "Hofmann", "Hartmann",
	"Lange", "Schmitt", "Werner", "Schmitz", "Krause", "Meier", "Lehmann", "Köhler",
	"Herrmann", "König", "Walter", "Mayer", "Huber", "Kaiser", "Fuchs", "Peters",
}

var streets = []string{
	"Lindenstraße", "Rheinallee", "Gartenweg", "Hauptstraße", "Schulstraße", "Bergstraße",
	"Birkenweg", "Am Markt", "Kirchstraße", "Rosenweg", "Ahornstraße", "Goethestraße",
}

type serviceType struct {
	Code, Name, Category string
	Price                int
}

var services = []serviceType{
	{"EB", "Einzelbetreuung", "einzelbetreuung", 3500},
	{"GB", "Gruppenbetreuung", "gruppenbetreuung", 1800},
	{"HW", "Hauswirtschaft", "hauswirtschaft", 3000},
	{"BG", "Begleitung", "begleitung", 3200},
	{"EL", "Entlastung", "entlastung", 3400},
	{"IH", "Individuelle Hilfe", "individuelle_hilfe", 3300},
	{"VP", "Verhinderungspflege", "verhinderungspflege", 3600},
}

// Run seeds three demo tenants with 40 clients and 12 employees each. It
// returns false when the demo data already exists; it then backfills bank
// details, client portal users and the planning demo that older seeds lack.
func Run(ctx context.Context, pool *pgxpool.Pool) (seeded bool, err error) {
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if err := db.WithActor(ctx, tx, db.Actor{Channel: "system", Job: "Demodaten"}); err != nil {
			return err
		}
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM tenants WHERE slug=$1)`, specs[0].Slug).Scan(&exists); err != nil {
			return err
		}
		if exists {
			if err := backfillBankDetails(ctx, tx); err != nil {
				return err
			}
			if err := backfillInsuranceNumbers(ctx, tx); err != nil {
				return err
			}
			if err := backfillTravelFlat(ctx, tx); err != nil {
				return err
			}
			if err := backfillClientUsers(ctx, tx); err != nil {
				return err
			}
			if err := backfillMonthStarts(ctx, tx); err != nil {
				return err
			}
			if err := seedChatRooms(ctx, tx); err != nil {
				return err
			}
			return backfillPlanningDemo(ctx, tx)
		}

		hash, err := auth.HashPassword("demo1234")
		if err != nil {
			return err
		}
		for i, spec := range specs {
			if err := seedTenant(ctx, tx, spec, i, hash); err != nil {
				return fmt.Errorf("seed %s: %w", spec.Slug, err)
			}
		}
		seeded = true
		return seedChatRooms(ctx, tx)
	})
	return seeded, err
}

// backfillBankDetails gives demo tenants seeded before bank details existed a
// test IBAN, so the demo keeps issuing invoices. Tenants that already have one
// are left alone.
func backfillBankDetails(ctx context.Context, q querier) error {
	for _, spec := range specs {
		if _, err := q.Exec(ctx, `
			UPDATE tenants SET account_holder=$2, iban=$3, bic=$4, bank_name=$5
			WHERE slug=$1 AND iban=''`,
			spec.Slug, spec.Name, spec.IBAN, spec.BIC, spec.BankName); err != nil {
			return fmt.Errorf("backfill bank details %s: %w", spec.Slug, err)
		}
	}
	return nil
}

// backfillInsuranceNumbers gives demo clients billed by assignment, seeded
// before the Versichertennummer existed, a fake one, so their invoices can
// still be issued.
func backfillInsuranceNumbers(ctx context.Context, q querier) error {
	for index, spec := range specs {
		rows, err := q.Query(ctx, `
			SELECT c.id::text FROM clients c JOIN tenants t ON t.id=c.tenant_id
			WHERE t.slug=$1 AND c.billing_mode='assignment' AND c.insurance_number=''
			ORDER BY c.created_at, c.id`, spec.Slug)
		if err != nil {
			return err
		}
		ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return err
		}
		for i, id := range ids {
			if _, err := q.Exec(ctx, `UPDATE clients SET insurance_number=$1 WHERE id=$2`,
				demoInsuranceNumber(index, i), id); err != nil {
				return fmt.Errorf("backfill insurance number %s: %w", spec.Slug, err)
			}
		}
	}
	return nil
}

// demoInsuranceNumber builds a fake but well-formed Krankenversichertennummer:
// a letter, eight digits and the check digit.
func demoInsuranceNumber(tenant, client int) string {
	letter := byte('A' + (tenant*7+client)%26)
	digits := fmt.Sprintf("%08d", 10000000+tenant*1000000+client*7919)
	return fmt.Sprintf("%c%s%d", letter, digits, kvnrCheckDigit(letter, digits))
}

// kvnrCheckDigit weights the letter's two-digit alphabet position and the
// eight digits alternately by 1 and 2 and sums the digit sums of the products.
func kvnrCheckDigit(letter byte, digits string) int {
	all := fmt.Sprintf("%02d%s", letter-'A'+1, digits)
	sum := 0
	for i, d := range all {
		p := int(d-'0') * (1 + i%2)
		sum += p/10 + p%10
	}
	return sum % 10
}

// querier is the part of a pool or transaction the backfills need.
type querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// demoSlugs are the slugs of the demo tenants.
func demoSlugs() []string {
	slugs := make([]string, len(specs))
	for i, spec := range specs {
		slugs[i] = spec.Slug
	}
	return slugs
}

// hangTravelFlat gives the tenant the default Anfahrtspauschale and makes it
// the add-on of the service, so the demo bills it with every visit.
func hangTravelFlat(ctx context.Context, q db.Executor, tenantID, serviceID string) error {
	flat, err := db.EnsureDefaultTravelFlat(ctx, q, tenantID)
	if err != nil {
		return err
	}
	_, err = q.Exec(ctx, `UPDATE service_types SET addon_service_type_id=$3 WHERE tenant_id=$1 AND id=$2`, tenantID, serviceID, flat)
	return err
}

// backfillTravelFlat hangs the Anfahrtspauschale on "Einzelbetreuung" of demo
// tenants seeded before it existed, unless the service already has an add-on.
func backfillTravelFlat(ctx context.Context, q db.Executor) error {
	for _, spec := range specs {
		var tenantID, serviceID string
		var addon *string
		err := q.QueryRow(ctx, `
			SELECT t.id::text, s.id::text, s.addon_service_type_id::text FROM tenants t
			JOIN service_types s ON s.tenant_id=t.id AND s.code=$2
			WHERE t.slug=$1`, spec.Slug, services[0].Code).Scan(&tenantID, &serviceID, &addon)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && addon != nil) {
			continue
		}
		if err != nil {
			return fmt.Errorf("backfill travel flat %s: %w", spec.Slug, err)
		}
		if err := hangTravelFlat(ctx, q, tenantID, serviceID); err != nil {
			return fmt.Errorf("backfill travel flat %s: %w", spec.Slug, err)
		}
	}
	return nil
}

// backfillClientUsers adds the client portal user to demo tenants seeded
// before it existed. It links the user to the tenant's first demo client, as
// a fresh seed does, and leaves tenants that already have the user alone.
func backfillClientUsers(ctx context.Context, q querier) error {
	hash, err := auth.HashPassword("demo1234")
	if err != nil {
		return err
	}
	first, last := clientName(0)
	for i, spec := range specs {
		if _, err := q.Exec(ctx, `
			INSERT INTO users (tenant_id, email, password_hash, name, role, client_id)
			SELECT t.id, $2, $3, c.first_name || ' ' || c.last_name, 'client', c.id
			FROM tenants t
			JOIN LATERAL (
				SELECT id, first_name, last_name FROM clients
				WHERE tenant_id=t.id AND first_name=$4 AND last_name=$5
				ORDER BY created_at, id LIMIT 1
			) c ON true
			WHERE t.slug=$1
			  AND NOT EXISTS (SELECT 1 FROM users WHERE tenant_id=t.id AND email=$2)`,
			spec.Slug, clientUserEmail(spec, i), hash, first, last); err != nil {
			return fmt.Errorf("backfill client user %s: %w", spec.Slug, err)
		}
	}
	return nil
}

// employeeName is the name of the i-th demo employee of the index-th tenant.
func employeeName(index, i int) (first, last string) {
	return firstNames[(i*3+index)%len(firstNames)], lastNames[(i*5+index*2)%len(lastNames)]
}

// clientName is the name of the i-th demo client of every tenant.
func clientName(i int) (first, last string) {
	return firstNames[(i*7+1)%len(firstNames)], lastNames[(i*11+3)%len(lastNames)]
}

// clientUserEmail is the login of the client portal user of the index-th demo tenant.
func clientUserEmail(spec tenantSpec, index int) string {
	if index == 0 {
		return "kunde@matthias.de"
	}
	return "kunde@" + spec.Slug + ".de"
}

func seedTenant(ctx context.Context, tx pgx.Tx, spec tenantSpec, index int, hash string) error {
	var tenantID string
	if err := tx.QueryRow(ctx, `
		INSERT INTO tenants (name, slug, street, zip, city, phone, email, tax_id, ik_number,
			office_address, office_lat, office_lng, geo_status, account_holder, iban, bic, bank_name)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,'manual',$13,$14,$15,$16) RETURNING id::text`,
		spec.Name, spec.Slug, spec.Street, spec.Zip, spec.City,
		"0211 "+fmt.Sprintf("%08d", 20000000+index*1111), "kontakt@"+spec.Slug+".de",
		spec.TaxID, spec.IK, spec.OfficeAddress, spec.Lat, spec.Lng,
		spec.Name, spec.IBAN, spec.BIC, spec.BankName).Scan(&tenantID); err != nil {
		return err
	}

	// Payers.
	payerIDs := make([]string, 0, 3)
	payerDefs := []struct {
		Name, Type, IK string
	}{
		{spec.City + " Pflegekasse", "pflegekasse", "10" + fmt.Sprintf("%07d", 432100+index)},
		{"Gesundheitskasse Rheinland", "pflegekasse", "10" + fmt.Sprintf("%07d", 432200+index)},
		{"Sozialamt " + spec.City, "social_welfare", "10" + fmt.Sprintf("%07d", 432300+index)},
	}
	for i, p := range payerDefs {
		var id string
		if err := tx.QueryRow(ctx, `
			INSERT INTO payers (tenant_id, name, type, ik_number, email, phone, street, zip, city,
				entlastung_payment, verhinderung_payment, umwandlung_payment)
			SELECT $1,$2,$3,$4,$5,$6,$7,$8,$9, own, own, own
			FROM (SELECT CASE WHEN $3='pflegekasse' THEN 'self' ELSE '' END AS own) preset RETURNING id::text`,
			tenantID, p.Name, p.Type, p.IK, "abrechnung@"+spec.Slug+".de",
			"0211 555-"+fmt.Sprintf("%04d", 1000+i), streets[(i+2)%len(streets)]+" "+(fmt.Sprint(20+i)),
			spec.Zip, spec.City).Scan(&id); err != nil {
			return err
		}
		payerIDs = append(payerIDs, id)
	}

	// Service catalogue.
	serviceIDs := make([]string, 0, len(services))
	for _, sv := range services {
		var id string
		if err := tx.QueryRow(ctx, `
			INSERT INTO service_types (tenant_id, code, name, category, price_cents, unit, active)
			VALUES ($1,$2,$3,$4,$5,'hour',true) RETURNING id::text`,
			tenantID, sv.Code, sv.Name, sv.Category, sv.Price).Scan(&id); err != nil {
			return err
		}
		serviceIDs = append(serviceIDs, id)
	}
	if err := hangTravelFlat(ctx, tx, tenantID, serviceIDs[0]); err != nil {
		return err
	}

	// Employees.
	employees := make([]employee, 0, 12)
	for i := 0; i < 12; i++ {
		first, last := employeeName(index, i)
		team := "Team A"
		if i%2 == 1 {
			team = "Team B"
		}
		weekly := 40.0
		employment := "full_time"
		vacation := 30.0
		switch i % 3 {
		case 1:
			weekly, employment, vacation = 30, "part_time", 28
		case 2:
			weekly, employment, vacation = 12, "minijob", 24
		}
		home := fmt.Sprintf("%s %d, %s %s", streets[(i+4)%len(streets)], 4+i*3, spec.Zip, spec.City)
		lat := coord(spec.Lat, i, 0.7)
		lng := coord(spec.Lng, i*2, 1.9)
		quals := `[{"name":"Betreuungskraft § 43b SGB XI","validUntil":"2027-12-31"},{"name":"Erste Hilfe","validUntil":"2027-06-30"}]`
		var id string
		if err := tx.QueryRow(ctx, `
			INSERT INTO employees (tenant_id, first_name, last_name, email, phone, employment_type,
				weekly_hours, vacation_days, vacation_carryover, qualifications, team, location,
				home_address, home_lat, home_lng, geo_status, start_date, active)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,'manual',$16,true) RETURNING id::text`,
			tenantID, first, last, fmt.Sprintf("%s.%s%d@example.de", strings.ToLower(ascii(first)), strings.ToLower(ascii(last)), i),
			"0170 "+fmt.Sprintf("%08d", 1234000+i), employment, weekly, vacation, 2.0, quals, team, spec.City,
			home, lat, lng, time.Now().AddDate(-1, 0, 0)).Scan(&id); err != nil {
			return err
		}
		employees = append(employees, employee{
			ID: id, First: first, Last: last, Team: team, Home: home, Lat: lat, Lng: lng, Weekly: weekly,
		})
	}

	// Users for each role. Demo credentials exist only in the first tenant.
	for i, role := range []string{"office", "pdl", "teamlead", "field"} {
		email := fmt.Sprintf("%s@%s.de", role, spec.Slug)
		name := "Büro " + spec.City
		team := ""
		var empID any
		switch role {
		case "office":
			name = "Büro " + spec.City
		case "pdl":
			name = "Pflegedienstleitung " + spec.City
		case "teamlead":
			name = "Teamleitung " + spec.City
			team = "Team A"
		case "field":
			name = employees[0].First + " " + employees[0].Last
			empID = employees[0].ID
			team = employees[0].Team
		}
		if index == 0 {
			switch role {
			case "office":
				email = "demo@matthias.de"
				name = "Demo Büro"
			case "pdl":
				email = "pdl@matthias.de"
				name = "Petra Pflegedienstleitung"
			case "teamlead":
				email = "team@matthias.de"
				name = "Thomas Teamleitung"
			case "field":
				email = "feld@matthias.de"
				name = employees[0].First + " " + employees[0].Last
			}
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO users (tenant_id, email, password_hash, name, role, employee_id, team)
			VALUES ($1,$2,$3,$4,$5,$6,$7)`,
			tenantID, email, hash, name, role, empID, team); err != nil {
			return fmt.Errorf("insert user %s: %w", email, err)
		}
		_ = i
	}

	// Clients.
	clients := make([]client, 0, 40)
	for i := 0; i < 40; i++ {
		first, last := clientName(i)
		billing := "assignment"
		if i%10 == 9 {
			billing = "private"
		}
		payer := payerIDs[i%len(payerIDs)]
		lat := coord(spec.Lat, i, 2.4)
		lng := coord(spec.Lng, i*3, 0.4)
		birth := fmt.Sprintf("%d-%02d-%02d", 1938+(i*3)%35, 1+(i*5)%12, 1+(i*7)%27)
		street := fmt.Sprintf("%s %d", streets[i%len(streets)], 2+(i*4)%97)
		// Most clients follow the legal Entlastungsbetrag; a few have their own.
		var budget *int
		if i%6 == 5 {
			own := 16000
			budget = &own
		}
		contacts := fmt.Sprintf(`[{"name":"%s %s","relation":"Angehörige/r","phone":"0171 %08d","email":"angehoerige%d@example.de","authorized":true}]`,
			firstNames[(i+5)%len(firstNames)], lastNames[(i+9)%len(lastNames)], 2000000+i, i)
		insurance := ""
		if billing == "assignment" {
			insurance = demoInsuranceNumber(index, i)
		}
		var id string
		if err := tx.QueryRow(ctx, `
			INSERT INTO clients (tenant_id, first_name, last_name, birth_date, care_level, street, zip, city,
				lat, lng, geo_status, phone, email, payer_id, billing_mode, assignment_signed, budget_cents,
				verhinderung_budget_cents, status, start_date, notes, contacts, insurance_number)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,'manual',$11,$12,$13,$14,$15,$16,$17,'active',$18,$19,$20,$21)
			RETURNING id::text`,
			tenantID, first, last, birth, 1+i%4, street, spec.Zip, spec.City, lat, lng,
			"0211 "+fmt.Sprintf("%08d", 3000000+i), fmt.Sprintf("kunde%d@example.de", i),
			payer, billing, true, budget, nil, time.Now().AddDate(0, -6, 0),
			"Betreuung nach § 45b SGB XI", contacts, insurance).Scan(&id); err != nil {
			return err
		}
		clients = append(clients, client{
			ID: id, First: first, Last: last, Billing: billing, PayerID: payer, Lat: lat, Lng: lng,
		})
	}

	// The client portal user sees only the first client's own data.
	clientEmail := clientUserEmail(spec, index)
	if _, err := tx.Exec(ctx, `
		INSERT INTO users (tenant_id, email, password_hash, name, role, client_id)
		VALUES ($1,$2,$3,$4,'client',$5)`,
		tenantID, clientEmail, hash, clients[0].First+" "+clients[0].Last, clients[0].ID); err != nil {
		return fmt.Errorf("insert user %s: %w", clientEmail, err)
	}

	// Assignments: each employee works three consecutive weekdays.
	today := truncateDay(time.Now())
	todayWeekday := isoWeekday(time.Now())
	slots := [][2]string{{"08:00", "10:00"}, {"10:30", "12:30"}, {"14:00", "16:00"}}
	assignments := make([]assignment, 0, 36)
	for ei, emp := range employees {
		for k := 0; k < 3; k++ {
			weekday := ((todayWeekday-1+ei*2+k)%7+7)%7 + 1
			svc := (ei + k) % len(services)
			cl := clients[(ei*3+k)%len(clients)]
			var id string
			if err := tx.QueryRow(ctx, `
				INSERT INTO assignments (tenant_id, client_id, employee_id, service_type_id, weekday,
					start_time, end_time, valid_from, valid_to, active, notes)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,NULL,true,'') RETURNING id::text`,
				tenantID, cl.ID, emp.ID, serviceIDs[svc], weekday,
				slots[k][0], slots[k][1], today.AddDate(0, 0, -56)).Scan(&id); err != nil {
				return err
			}
			assignments = append(assignments, assignment{
				ID: id, ClientID: cl.ID, EmployeeID: emp.ID, ServiceID: serviceIDs[svc],
				StartTime: slots[k][0], EndTime: slots[k][1], Weekday: weekday,
				Price: services[svc].Price,
			})
		}
	}

	// Tours that fill the Soll of every carer, on top of the three series each has.
	office, err := officeUser(ctx, tx, tenantID)
	if err != nil {
		return err
	}
	plan := roster{tenantID: tenantID, employees: employees, clients: clients, serviceIDs: serviceIDs, officeID: office}
	tours, err := planTours(ctx, tx, plan, today)
	if err != nil {
		return fmt.Errorf("plan tours: %w", err)
	}
	assignments = append(assignments, tours...)

	// Visits for six past weeks and two future weeks. Everything up to the end
	// of next week is published; the rest stays a draft for the publish demo.
	if err := insertSeriesVisits(ctx, tx, tenantID, assignments, today.AddDate(0, 0, -42), today); err != nil {
		return err
	}

	// One running visit for the demo field employee today, when one exists.
	_, _ = tx.Exec(ctx, `
		UPDATE visits SET status='in_progress', actual_start=now() - interval '25 minutes', actual_end=NULL
		WHERE id = (
			SELECT id FROM visits
			WHERE tenant_id=$1 AND employee_id=$2 AND planned_start >= $3 AND planned_start < $4
			ORDER BY planned_start LIMIT 1
		)`, tenantID, employees[0].ID, today, today.AddDate(0, 0, 1))

	// Open demand, a household with a deviating Anfahrtspauschale and particulars.
	if err := seedPlanningExtras(ctx, tx, plan, today); err != nil {
		return fmt.Errorf("planning demo: %w", err)
	}

	// Absences: approved vacation, sick today and one pending request.
	nextMonday := today.AddDate(0, 0, -(todayWeekday-1)).AddDate(0, 0, 7)
	absenceDefs := []struct {
		emp    int
		typ    string
		status string
		start  time.Time
		end    time.Time
		days   float64
		note   string
	}{
		{1, "vacation", "approved", today.AddDate(0, 0, -21), today.AddDate(0, 0, -17), 5, "Erholungsurlaub"},
		{2, "vacation", "approved", nextMonday, nextMonday.AddDate(0, 0, 2), 3, "Familienurlaub"},
		{3, "sick", "approved", today, today.AddDate(0, 0, 1), 2, "Krankmeldung liegt vor"},
		{4, "vacation", "requested", today.AddDate(0, 0, 14), today.AddDate(0, 0, 16), 3, "Kurzurlaub"},
		{5, "other", "approved", today, today, 1, "Arzttermin"},
	}
	for _, a := range absenceDefs {
		if _, err := tx.Exec(ctx, `
			INSERT INTO absences (tenant_id, employee_id, type, start_date, end_date, days, status, note, decided_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
			tenantID, employees[a.emp].ID, a.typ, a.start, a.end, a.days, a.status, a.note,
			decisionTime(a.status)); err != nil {
			return err
		}
	}

	// Invoices for the previous month from completed visits.
	prevStart := monthStart(today).AddDate(0, -1, 0)
	prevEnd := prevStart.AddDate(0, 1, 0)
	issueDate := prevEnd.Add(9 * time.Hour)
	seq := 0
	for _, cl := range clients {
		seq++
		rows, err := tx.Query(ctx, `
			SELECT v.service_type_id::text, s.name, v.price_cents,
			       ROUND(SUM(EXTRACT(EPOCH FROM (v.actual_end-v.actual_start))/60.0))::int
			FROM visits v JOIN service_types s ON s.id=v.service_type_id
			WHERE v.tenant_id=$1 AND v.client_id=$2 AND v.status='completed'
			  AND v.actual_end IS NOT NULL AND v.actual_start IS NOT NULL
			  AND v.planned_start >= $3 AND v.planned_start < $4
			GROUP BY v.service_type_id, s.name, v.price_cents
			ORDER BY s.name`, tenantID, cl.ID, prevStart, prevEnd)
		if err != nil {
			return err
		}
		type line struct {
			ServiceID, Name string
			Price, Minutes  int
		}
		lines := make([]line, 0, 4)
		for rows.Next() {
			var l line
			if err := rows.Scan(&l.ServiceID, &l.Name, &l.Price, &l.Minutes); err != nil {
				rows.Close()
				return err
			}
			lines = append(lines, l)
		}
		rows.Close()
		if len(lines) == 0 {
			seq--
			continue
		}
		total := 0
		for _, l := range lines {
			total += int(math.Round(float64(l.Minutes) * float64(l.Price) / 60.0))
		}
		status := "issued"
		var paidAt any
		if seq == 1 {
			status = "paid"
			paidAt = issueDate.AddDate(0, 0, 7)
		}
		payerID, term := any(nil), 10
		if cl.Billing == "assignment" {
			payerID, term = cl.PayerID, 28
		}
		number := fmt.Sprintf("RE-%d-%04d", issueDate.Year(), seq)
		var invoiceID string
		if err := tx.QueryRow(ctx, `
			INSERT INTO invoices (tenant_id, number, client_id, payer_id, period_start, period_end, status,
				subtotal_cents, total_cents, issued_at, due_date, paid_at, notes)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$8,$9,$10,$11,$12) RETURNING id::text`,
			tenantID, number, cl.ID, payerID, prevStart, prevEnd.AddDate(0, 0, -1), status,
			total, issueDate, issueDate.AddDate(0, 0, term), paidAt,
			"Sammelrechnung "+prevStart.Format("01/2006")).Scan(&invoiceID); err != nil {
			return err
		}
		for i, l := range lines {
			amount := int(math.Round(float64(l.Minutes) * float64(l.Price) / 60.0))
			if _, err := tx.Exec(ctx, `
				INSERT INTO invoice_lines (tenant_id, invoice_id, service_type_id, description, quantity_minutes,
					unit_price_cents, amount_cents, line_no)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
				tenantID, invoiceID, l.ServiceID, l.Name, l.Minutes, l.Price, amount, i+1); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `
			UPDATE visits SET invoice_id=$1
			WHERE tenant_id=$2 AND client_id=$3 AND status='completed' AND invoice_id IS NULL
			  AND planned_start >= $4 AND planned_start < $5`,
			invoiceID, tenantID, cl.ID, prevStart, prevEnd); err != nil {
			return err
		}
	}

	// Trips for completed visits from the previous month onwards.
	empByID := make(map[string]employee, len(employees))
	for _, e := range employees {
		empByID[e.ID] = e
	}
	type dayVisit struct {
		ID, EmployeeID, ClientName string
		Lat, Lng                   float64
		Start                      time.Time
	}
	rows, err := tx.Query(ctx, `
		SELECT v.id::text, v.employee_id::text, c.first_name || ' ' || c.last_name, c.lat, c.lng, v.planned_start
		FROM visits v JOIN clients c ON c.id=v.client_id
		WHERE v.tenant_id=$1 AND v.status='completed' AND v.actual_end IS NOT NULL
		  AND v.planned_start >= $2 AND v.planned_start < $3
		ORDER BY v.employee_id, v.planned_start`, tenantID, prevStart, today.AddDate(0, 0, 1))
	if err != nil {
		return err
	}
	visits := make([]dayVisit, 0, 512)
	for rows.Next() {
		var v dayVisit
		if err := rows.Scan(&v.ID, &v.EmployeeID, &v.ClientName, &v.Lat, &v.Lng, &v.Start); err != nil {
			rows.Close()
			return err
		}
		visits = append(visits, v)
	}
	rows.Close()

	for i := 0; i < len(visits); {
		j := i
		day := visits[i].Start
		for j < len(visits) && visits[j].EmployeeID == visits[i].EmployeeID &&
			sameDay(visits[j].Start, day) {
			j++
		}
		emp := empByID[visits[i].EmployeeID]
		if emp.ID != "" {
			first := visits[i]
			if err := insertSeedTrip(ctx, tx, tenantID, emp, first.ID, day, emp.Home, emp.Lat, emp.Lng,
				first.ClientName, first.Lat, first.Lng); err != nil {
				return err
			}
			for k := i; k < j-1; k++ {
				from, to := visits[k], visits[k+1]
				if from.ClientName == to.ClientName {
					continue
				}
				if err := insertSeedTrip(ctx, tx, tenantID, emp, to.ID, day,
					from.ClientName, from.Lat, from.Lng, to.ClientName, to.Lat, to.Lng); err != nil {
					return err
				}
			}
			last := visits[j-1]
			if err := insertSeedTrip(ctx, tx, tenantID, emp, last.ID, day,
				last.ClientName, last.Lat, last.Lng, emp.Home, emp.Lat, emp.Lng); err != nil {
				return err
			}
		}
		i = j
	}

	// One approved travel statement for the demo employee, previous month.
	if index == 0 {
		var (
			totalKm    float64
			totalCents int
			count      int
		)
		if err := tx.QueryRow(ctx, `
			SELECT COALESCE(SUM(distance_km),0), COALESCE(SUM(amount_cents),0), count(*)
			FROM trips WHERE tenant_id=$1 AND employee_id=$2 AND trip_date >= $3 AND trip_date < $4`,
			tenantID, employees[0].ID, prevStart, prevEnd).Scan(&totalKm, &totalCents, &count); err != nil {
			return err
		}
		if count > 0 {
			approvedAt := issueDate.AddDate(0, 0, 10)
			var statementID string
			if err := tx.QueryRow(ctx, `
				INSERT INTO travel_statements (tenant_id, employee_id, period_start, period_end, total_km,
					total_cents, status, submitted_at, approved_at, note)
				VALUES ($1,$2,$3,$4,$5,$6,'approved',$7,$8,'Geprüft und freigegeben') RETURNING id::text`,
				tenantID, employees[0].ID, prevStart, prevEnd.AddDate(0, 0, -1), round1(totalKm), totalCents,
				approvedAt.AddDate(0, 0, -1), approvedAt).Scan(&statementID); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `
				UPDATE trips SET statement_id=$1
				WHERE tenant_id=$2 AND employee_id=$3 AND trip_date >= $4 AND trip_date < $5`,
				statementID, tenantID, employees[0].ID, prevStart, prevEnd); err != nil {
				return err
			}
		}
	}

	return nil
}

func insertSeedTrip(ctx context.Context, tx pgx.Tx, tenantID string, emp employee, visitID string,
	day time.Time, fromLabel string, fromLat, fromLng float64, toLabel string, toLat, toLng float64) error {
	km := round1(haversine(fromLat, fromLng, toLat, toLng) * 1.3)
	if km <= 0 {
		return nil
	}
	amount := int(math.Round(km * 30))
	_, err := tx.Exec(ctx, `
		INSERT INTO trips (tenant_id, employee_id, visit_id, trip_date, from_label, from_lat, from_lng,
			to_label, to_lat, to_lng, distance_km, distance_source, rate_cents, amount_cents, status)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,'haversine',30,$12,'complete')`,
		tenantID, emp.ID, visitID, truncateDay(day), fromLabel, fromLat, fromLng,
		toLabel, toLat, toLng, km, amount)
	return err
}

func haversine(lat1, lng1, lat2, lng2 float64) float64 {
	const radius = 6371.0
	rad := func(v float64) float64 { return v * math.Pi / 180 }
	dLat := rad(lat2 - lat1)
	dLng := rad(lng2 - lng1)
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(rad(lat1))*math.Cos(rad(lat2))*math.Sin(dLng/2)*math.Sin(dLng/2)
	return 2 * radius * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
}

func coord(base float64, i int, salt float64) float64 {
	return base + math.Sin(float64(i)*1.7+salt)*0.016
}

func truncateDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local)
}

// insertSeriesVisits creates the visits of the series from from to two weeks
// after today: completed when they are over, published up to the end of next
// week and a draft after it.
func insertSeriesVisits(ctx context.Context, c querier, tenantID string, series []assignment, from, today time.Time) error {
	// Everything before yesterday counts as reviewed, so the demo can walk the
	// day review on yesterday's visits and release a month by noting the
	// signatures of its clients.
	reviewedBefore := today.AddDate(0, 0, -1)
	draftFrom := today.AddDate(0, 0, 14-(isoWeekday(today)-1))
	for _, a := range series {
		for d := from; !d.After(today.AddDate(0, 0, 14)); d = d.AddDate(0, 0, 1) {
			if !a.runsOn(d) {
				continue
			}
			start, err := time.ParseInLocation("2006-01-02 15:04", d.Format("2006-01-02")+" "+a.StartTime, time.Local)
			if err != nil {
				continue
			}
			end, err := time.ParseInLocation("2006-01-02 15:04", d.Format("2006-01-02")+" "+a.EndTime, time.Local)
			if err != nil {
				continue
			}
			status := "planned"
			var actualStart, actualEnd, reviewedAt any
			notes := ""
			if end.Before(time.Now()) {
				status = "completed"
				as := start.Add(2 * time.Minute)
				ae := end.Add(time.Duration(2+len(a.ID)%6) * time.Minute)
				actualStart, actualEnd = as, ae
				notes = "Leistung erbracht, Kunde war anwesend."
				if start.Before(reviewedBefore) {
					reviewedAt = ae
				}
			}
			if _, err := c.Exec(ctx, `
				INSERT INTO visits (tenant_id, assignment_id, client_id, employee_id, service_type_id,
					planned_start, planned_end, actual_start, actual_end, status, price_cents, notes, photo_urls,
					published_at, reviewed_at)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,'[]',CASE WHEN $13 THEN now() END,$14)`,
				tenantID, a.ID, a.ClientID, a.EmployeeID, a.ServiceID, start, end,
				actualStart, actualEnd, status, a.Price, notes, d.Before(draftFrom), reviewedAt); err != nil {
				return err
			}
		}
	}
	return nil
}

// runsOn says whether the series has a visit on the day.
func (a assignment) runsOn(day time.Time) bool {
	if isoWeekday(day) != a.Weekday {
		return false
	}
	if a.IntervalWeeks < 2 {
		return true
	}
	utc := func(t time.Time) time.Time { return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC) }
	monday := utc(day).AddDate(0, 0, -(isoWeekday(day) - 1))
	weeks := int(monday.Sub(utc(a.Anchor)).Hours() / 24 / 7)
	return ((weeks%a.IntervalWeeks)+a.IntervalWeeks)%a.IntervalWeeks == 0
}

func monthStart(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.Local)
}

func sameDay(a, b time.Time) bool {
	return a.Year() == b.Year() && a.YearDay() == b.YearDay()
}

func decisionTime(status string) any {
	if status == "approved" {
		return time.Now()
	}
	return nil
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

func ascii(s string) string {
	replacer := strings.NewReplacer("ä", "ae", "ö", "oe", "ü", "ue", "Ä", "Ae", "Ö", "Oe", "Ü", "Ue", "ß", "ss")
	return replacer.Replace(s)
}

// backfillMonthStarts moves the demo periods of an earlier seed one day
// forward. That seed passed local midnight of the first day to a DATE column
// as UTC, so the November invoices ran from 31 October and the household
// agreement started on 31 October. A period counts as shifted when it is a whole
// calendar month moved one day back, so a partial period of a planner stays; an
// agreement when the day after its start is the first of a month and its start is not.
func backfillMonthStarts(ctx context.Context, q querier) error {
	for _, stmt := range []string{
		`UPDATE invoices SET period_start=period_start+1, period_end=period_end+1
		 WHERE tenant_id IN (SELECT id FROM tenants WHERE slug = ANY($1))
		   AND period_start+1 = date_trunc('month', period_start+1)::date
		   AND period_end+1 = (date_trunc('month', period_start+1) + interval '1 month - 1 day')::date
		   AND period_start <> date_trunc('month', period_start)::date`,
		`UPDATE travel_statements SET period_start=period_start+1, period_end=period_end+1
		 WHERE tenant_id IN (SELECT id FROM tenants WHERE slug = ANY($1))
		   AND period_start+1 = date_trunc('month', period_start+1)::date
		   AND period_end+1 = (date_trunc('month', period_start+1) + interval '1 month - 1 day')::date
		   AND period_start <> date_trunc('month', period_start)::date`,
		`UPDATE client_addon_prices SET valid_from=valid_from+1
		 WHERE tenant_id IN (SELECT id FROM tenants WHERE slug = ANY($1))
		   AND note LIKE 'Gleicher Haushalt wie%'
		   AND valid_from+1 = date_trunc('month', valid_from+1)::date
		   AND valid_from <> date_trunc('month', valid_from)::date`,
	} {
		if _, err := q.Exec(ctx, stmt, demoSlugs()); err != nil {
			return fmt.Errorf("backfill month starts: %w", err)
		}
	}
	return nil
}
