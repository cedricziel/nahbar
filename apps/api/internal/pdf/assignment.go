package pdf

import (
	"bytes"
	"strings"
)

// AssignmentDeclaration is the Abtretungserklärung a client signed digitally.
type AssignmentDeclaration struct {
	Insured Insured
	Text    string
	// Signature is the PNG the client signed with, SignedOn the day and Place
	// where, as they print.
	Signature       []byte
	SignedOn, Place string
}

// AssignmentDeclarationPDF renders the signed declaration for the Pflegekasse.
// It returns false when the signature is not a readable PNG.
func AssignmentDeclarationPDF(p Provider, d AssignmentDeclaration) ([]byte, bool, error) {
	const width, signatureHeight = 170.0, 22.0
	doc := newDocument("Abtretungserklärung "+d.Insured.Name, p.Name, 20)
	line := func(size, h float64, style, s string) {
		doc.SetFont(fontFamily, style, size)
		doc.CellFormat(width, h, s, "", 1, "L", false, 0, "")
	}
	line(16, 9, "B", p.Name)
	line(9, 5, "", p.Street)
	line(9, 5, "", strings.TrimSpace(p.Zip+" "+p.City))
	if p.IKNumber != "" {
		line(9, 5, "", "IK-Nummer: "+p.IKNumber)
	}
	doc.Ln(10)
	line(15, 9, "B", "Abtretungserklärung")
	doc.Ln(3)
	for _, m := range [][2]string{
		{"Versicherte Person", d.Insured.Name},
		{"Geburtsdatum", d.Insured.BirthDate},
		{"Versichertennummer", d.Insured.InsuranceNumber},
	} {
		if m[1] == "" {
			continue
		}
		doc.SetFont(fontFamily, "", 10)
		doc.CellFormat(45, 6, m[0], "", 0, "L", false, 0, "")
		line(10, 6, "B", m[1])
	}
	doc.Ln(8)
	doc.SetFont(fontFamily, "", 11)
	doc.MultiCell(width, 6, d.Text, "", "L", false)
	doc.Ln(12)

	x, y := doc.GetX(), doc.GetY()
	b, ok := registerSignature(doc, d.Signature, "signature")
	if !ok {
		return nil, false, nil
	}
	drawSignature(doc, "signature", b, x, y, 80, signatureHeight)
	doc.Line(x, y+signatureHeight, x+80, y+signatureHeight)
	doc.SetXY(x, y+signatureHeight+1)
	line(9, 5, "", d.Insured.Name+", "+d.SignedOn)
	line(9, 5, "", "Digital unterschrieben "+d.Place)

	var buf bytes.Buffer
	if err := doc.Output(&buf); err != nil {
		return nil, true, err
	}
	return buf.Bytes(), true, nil
}
