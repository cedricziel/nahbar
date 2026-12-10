package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"

	"matthias/api/internal/zone"
)

type exportedInvoice struct {
	Number, ClientName, PayerName, PayerIK, Status, CancelsNumber string
	Issued                                                        time.Time
	Due, Paid                                                     *time.Time
	SubtotalCents, TotalCents                                     int
	// CarryoverCents is the part of the total that carries earlier invoices.
	CarryoverCents int
}

// exportInvoices lists every numbered invoice issued in [from, to] for the
// accounting: drafts are left out. A cancelled invoice stays in the export with
// its original amount, and its credit note (negative total) follows on its own
// date, so the accounting sees both postings.
func (s *Server) exportInvoices(w http.ResponseWriter, r *http.Request) {
	c := claimsFrom(r.Context())
	q := r.URL.Query()
	from, errFrom := parseDate(q.Get("from"))
	to, errTo := parseDate(q.Get("to"))
	format := q.Get("format")
	switch {
	case errFrom != nil || errTo != nil:
		fail(w, http.StatusBadRequest, "from and to must be YYYY-MM-DD")
		return
	case to.Before(from):
		fail(w, http.StatusBadRequest, "to must not be before from")
		return
	case format != "csv" && format != "datev":
		fail(w, http.StatusBadRequest, "format must be csv or datev")
		return
	case format == "datev" && from.Year() != to.Year():
		// Belegdatum carries no year, so a batch must stay within one fiscal year.
		fail(w, http.StatusBadRequest, "a DATEV export must stay within one calendar year")
		return
	}

	invoices, err := s.loadExportInvoices(r, c.TenantID, from, to)
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not load invoices")
		return
	}
	period := from.Format(dayLayout) + "_" + to.Format(dayLayout)
	if format == "csv" {
		err = writeInvoiceCSV(w, period, invoices)
	} else {
		err = s.writeDATEV(w, r, c.TenantID, from, to, period, invoices)
	}
	if err != nil {
		fail(w, http.StatusInternalServerError, "could not write export")
		return
	}
	s.audit(r, "export", "invoice", "", nil, map[string]any{
		"format": format, "from": from.Format(dayLayout), "to": to.Format(dayLayout), "count": len(invoices),
	})
}

func (s *Server) loadExportInvoices(r *http.Request, tenantID string, from, to time.Time) ([]exportedInvoice, error) {
	zoneName := zone.Name()
	rows, err := s.q(r).Query(r.Context(), `
		SELECT i.number, (i.issued_at AT TIME ZONE '`+zoneName+`')::date, i.due_date,
		       (i.paid_at AT TIME ZONE '`+zoneName+`')::date, c.first_name || ' ' || c.last_name,
		       COALESCE(p.name,''), COALESCE(p.ik_number,''), i.status, i.subtotal_cents, i.total_cents,
		       COALESCE(o.number,''), `+carryoverSum+`
		FROM invoices i
		JOIN clients c ON c.id=i.client_id
		LEFT JOIN payers p ON p.id=i.payer_id
		LEFT JOIN invoices o ON o.id=i.cancels_invoice_id
		WHERE i.tenant_id=$1 AND i.status <> 'draft' AND i.number IS NOT NULL
		  AND (i.issued_at AT TIME ZONE '`+zoneName+`')::date BETWEEN $2 AND $3
		ORDER BY i.issued_at, i.number`, tenantID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []exportedInvoice
	for rows.Next() {
		var inv exportedInvoice
		if err := rows.Scan(&inv.Number, &inv.Issued, &inv.Due, &inv.Paid, &inv.ClientName, &inv.PayerName,
			&inv.PayerIK, &inv.Status, &inv.SubtotalCents, &inv.TotalCents, &inv.CancelsNumber, &inv.CarryoverCents); err != nil {
			return nil, err
		}
		out = append(out, inv)
	}
	return out, rows.Err()
}

func writeInvoiceCSV(w http.ResponseWriter, period string, invoices []exportedInvoice) error {
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="rechnungen_`+period+`.csv"`)
	cw := newCSVWriter(w)
	cw.write(invoiceExportHeader...)
	for _, inv := range invoices {
		cw.write(invoiceExportRow(inv)...)
	}
	return cw.finish()
}

func (s *Server) writeDATEV(w http.ResponseWriter, r *http.Request, tenantID string, from, to time.Time,
	period string, invoices []exportedInvoice) error {
	settings, err := s.loadDATEVSettings(r, tenantID)
	if err != nil {
		return err
	}
	body, err := datevBatch(settings, from, to, time.Now(), invoices)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "text/csv; charset=windows-1252")
	w.Header().Set("Content-Disposition", `attachment; filename="EXTF_Buchungsstapel_`+period+`.csv"`)
	_, err = w.Write(body)
	return err
}

var invoiceExportHeader = []string{
	"Rechnungsnummer", "Rechnungsdatum", "Fällig am", "Empfänger", "IK", "Klient",
	"Netto", "Brutto", "Status", "Bezahlt am", "Storno zu",
}

var invoiceStatusLabels = map[string]string{"issued": "ausgestellt", "paid": "bezahlt", "cancelled": "storniert"}

func invoiceExportRow(inv exportedInvoice) []string {
	recipient := inv.PayerName
	if recipient == "" {
		recipient = "Privat"
	}
	return []string{
		inv.Number, deDay(inv.Issued), optionalDay(inv.Due), recipient, inv.PayerIK, inv.ClientName,
		decimalCents(inv.SubtotalCents), decimalCents(inv.TotalCents),
		invoiceStatusLabels[inv.Status], optionalDay(inv.Paid), inv.CancelsNumber,
	}
}

func optionalDay(t *time.Time) string {
	if t == nil {
		return ""
	}
	return deDay(*t)
}

// decimalCents formats cents with a decimal comma, e.g. -3000 as "-30,00".
func decimalCents(cents int) string {
	sign := ""
	if cents < 0 {
		sign, cents = "-", -cents
	}
	return fmt.Sprintf("%s%d,%02d", sign, cents/100, cents%100)
}

// datevBatch renders a DATEV EXTF "Buchungsstapel" (header version 700,
// category 21, format version 13) as specified in the DATEV developer portal,
// developer.datev.de/datev/platform/en/dtvf: Windows-1252, semicolons, CRLF;
// line 1 is the 31-field header, line 2 the 125 column names, then one posting
// per invoice. Only the mandatory columns plus Belegfeld 1/2 and Buchungstext
// are filled. Invoices post debtor to revenue (S); credit notes reverse that
// (H) with Belegfeld 1 set to the cancelled invoice so its open item clears.
// Payments are not exported.
func datevBatch(d datevSettings, from, to, now time.Time, invoices []exportedInvoice) ([]byte, error) {
	var b strings.Builder
	line := func(width int, fields ...string) {
		b.WriteString(strings.Join(fields, ";"))
		b.WriteString(strings.Repeat(";", width-len(fields)))
		b.WriteString("\r\n")
	}
	created := strings.Replace(now.Format("20060102150405.000"), ".", "", 1)
	line(31, `"EXTF"`, "700", "21", `"Buchungsstapel"`, "13", created, "", `"RE"`, "", "",
		strconv.Itoa(d.ConsultantNumber), strconv.Itoa(d.ClientNumber),
		fmt.Sprintf("%d0101", from.Year()), "4", from.Format("20060102"), to.Format("20060102"),
		`"Rechnungsausgang"`, "", "1", "0", "0", `"EUR"`)
	b.WriteString(datevColumns + "\r\n")
	for _, inv := range invoices {
		revenue := inv.TotalCents - inv.CarryoverCents
		if revenue == 0 {
			continue
		}
		side, voucher, ref, text := "S", inv.Number, "", inv.ClientName
		if revenue < 0 {
			side, ref, text = "H", inv.Number, "Storno "+inv.ClientName
			if inv.CancelsNumber != "" {
				voucher = inv.CancelsNumber
			}
		}
		line(125, strings.TrimPrefix(decimalCents(revenue), "-"), datevText(side), `"EUR"`, "", "", "",
			strconv.Itoa(d.DebtorAccount), strconv.Itoa(d.RevenueAccount), "", inv.Issued.Format("0201"),
			datevText(voucher), datevText(ref), "", datevText(truncateRunes(text, 60)))
	}
	return encoding.ReplaceUnsupported(charmap.Windows1252.NewEncoder()).Bytes([]byte(b.String()))
}

func datevText(s string) string {
	if s == "" {
		return ""
	}
	return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
}

func truncateRunes(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

// datevColumns is line 2 of a Buchungsstapel, format version 13.
const datevColumns = "Umsatz (ohne Soll/Haben-Kz);Soll/Haben-Kennzeichen;WKZ Umsatz;Kurs;Basisumsatz;WKZ Basisumsatz;Konto;Gegenkonto (ohne BU-Schlüssel);BU-Schlüssel;Belegdatum;" +
	"Belegfeld 1;Belegfeld 2;Skonto;Buchungstext;Postensperre;Diverse Adressnummer;Geschäftspartnerbank;Sachverhalt;Zinssperre;Beleglink;" +
	"Beleginfo – Art 1;Beleginfo – Inhalt 1;Beleginfo – Art 2;Beleginfo – Inhalt 2;Beleginfo – Art 3;Beleginfo – Inhalt 3;Beleginfo – Art 4;Beleginfo – Inhalt 4;Beleginfo – Art 5;Beleginfo – Inhalt 5;" +
	"Beleginfo – Art 6;Beleginfo – Inhalt 6;Beleginfo – Art 7;Beleginfo – Inhalt 7;Beleginfo – Art 8;Beleginfo – Inhalt 8;KOST1 – Kostenstelle;KOST2 – Kostenstelle;Kost Menge;EU-Land u. USt-IdNr.;" +
	"EU-Steuersatz;Abw. Versteuerungsart;Sachverhalt L+L;Funktionsergänzung L+L;BU 49 Hauptfunktionstyp;BU 49 Hauptfunktionsnummer;BU 49 Funktionsergänzung;Zusatzinformation – Art 1;Zusatzinformation – Inhalt 1;Zusatzinformation – Art 2;" +
	"Zusatzinformation – Inhalt 2;Zusatzinformation – Art 3;Zusatzinformation – Inhalt 3;Zusatzinformation – Art 4;Zusatzinformation – Inhalt 4;Zusatzinformation – Art 5;Zusatzinformation – Inhalt 5;Zusatzinformation – Art 6;Zusatzinformation – Inhalt 6;Zusatzinformation – Art 7;" +
	"Zusatzinformation – Inhalt 7;Zusatzinformation – Art 8;Zusatzinformation – Inhalt 8;Zusatzinformation – Art 9;Zusatzinformation – Inhalt 9;Zusatzinformation – Art 10;Zusatzinformation – Inhalt 10;Zusatzinformation – Art 11;Zusatzinformation – Inhalt 11;Zusatzinformation – Art 12;" +
	"Zusatzinformation – Inhalt 12;Zusatzinformation – Art 13;Zusatzinformation – Inhalt 13;Zusatzinformation – Art 14;Zusatzinformation – Inhalt 14;Zusatzinformation – Art 15;Zusatzinformation – Inhalt 15;Zusatzinformation – Art 16;Zusatzinformation – Inhalt 16;Zusatzinformation – Art 17;" +
	"Zusatzinformation – Inhalt 17;Zusatzinformation – Art 18;Zusatzinformation – Inhalt 18;Zusatzinformation – Art 19;Zusatzinformation – Inhalt 19;Zusatzinformation – Art 20;Zusatzinformation – Inhalt 20;Stück;Gewicht;Zahlweise;" +
	"Forderungsart;Veranlagungsjahr;Zugeordnete Fälligkeit;Skontotyp;Auftragsnummer;Buchungstyp;USt-Schlüssel (Anzahlungen);EU-Mitgliedstaat (Anzahlungen);Sachverhalt L+L (Anzahlungen);EU-Steuersatz (Anzahlungen);" +
	"Erlöskonto (Anzahlungen);Herkunft-Kz;Leerfeld;KOST-Datum;SEPA-Mandatsreferenz;Skontosperre;Gesellschaftername;Beteiligtennummer;Identifikationsnummer;Zeichnernummer;" +
	"Postensperre bis;Bezeichnung;Kennzeichen;Festschreibung;Leistungsdatum;Datum Zuord.;Fälligkeit;Generalumkehr;Steuersatz;Land;" +
	"Abrechnungsreferent;BVV-Position;EU-Mitgliedstaat u. UStID (Ursprung);EU-Steuersatz (Ursprung);Abw. Skontokonto"
