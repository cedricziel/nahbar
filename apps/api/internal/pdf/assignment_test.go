package pdf

import (
	"strings"
	"testing"

	"matthias/api/internal/pdf/pdftest"
)

func TestAssignmentDeclarationRefusesAnUnreadableSignature(t *testing.T) {
	_, readable, err := AssignmentDeclarationPDF(Provider{Name: "Muster"}, AssignmentDeclaration{Signature: []byte("no png")})
	if err != nil || readable {
		t.Errorf("readable %v, error %v", readable, err)
	}
}

func TestAssignmentDeclarationLeavesOutUnknownMasterData(t *testing.T) {
	body, readable, err := AssignmentDeclarationPDF(Provider{Name: "Muster"},
		AssignmentDeclaration{Insured: Insured{Name: "Karl Kunde"}, Text: "Ich beauftrage", Signature: signaturePNG(t)})
	if err != nil || !readable {
		t.Fatalf("readable %v, error %v", readable, err)
	}
	text := pdftest.Text(body)
	if !strings.Contains(text, "Versicherte Person") || strings.Contains(text, "Versichertennummer") || strings.Contains(text, "IK-Nummer") {
		t.Errorf("unexpected document\n%s", text)
	}
}
