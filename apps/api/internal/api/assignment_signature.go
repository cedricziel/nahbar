package api

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"matthias/api/internal/pdf"
)

// Abtretungserklärung digital unterschreiben (openspec change
// "abtretung-bei-unterschrift"): the office prepares the declaration, the
// client signs it in her own login or on a device of the office.

const (
	signedInOwnLogin     = "own_login"
	signedOnOfficeDevice = "office_device"
)

var signaturePlaces = map[string]string{
	signedInOwnLogin:     "im eigenen Zugang",
	signedOnOfficeDevice: "auf einem Gerät des Betreuungsdienstes",
}

// inForce is the condition that declaration d counts: on paper always, a
// digital one once it is signed.
const inForce = `(d.source='paper' OR d.signed_at IS NOT NULL)`

var assignmentBudgetNames = map[string]string{
	budgetEntlastung:   "Entlastungsbetrag",
	budgetVerhinderung: "Verhinderungspflege",
	budgetUmwandlung:   "Umwandlungsanspruch",
}

// declarationText is what the client signs, valid from the given day until
// she withdraws it.
func declarationText(budget, from, provider string) string {
	return "Ich beauftrage die Pflegekasse, die mir zustehenden Leistungen nach " + assignmentParagraphs[budget] +
		" ab dem " + deDate(from) + " bis auf Widerruf an die " + provider + " zu zahlen."
}

// declarationSigner names where a signature the caller takes is given: her own
// login for the client herself, a device of the office for those who edit
// clients. Others may neither sign nor open the signed document.
func declarationSigner(c *Caller, clientID string) (string, *actionError) {
	switch {
	case isClientAccount(c) && c.ClientID == clientID:
		return signedInOwnLogin, nil
	case isClientAccount(c):
		return "", refuse(http.StatusNotFound, "client not found")
	case can(c, "klienten.bearbeiten"):
		return signedOnOfficeDevice, nil
	}
	return "", refuse(http.StatusForbidden, "not allowed for this role")
}

func (s *Server) signAssignmentDeclaration(w http.ResponseWriter, r *http.Request) {
	var req signRequest
	if decode(r, &req) != nil {
		fail(w, http.StatusBadRequest, "invalid payload")
		return
	}
	d, refusal := s.env(r).signDeclaration(chi.URLParam(r, "id"), chi.URLParam(r, "declarationId"), req.SignatureData)
	if refusal != nil {
		refusal.write(w)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

// signDeclaration puts the client's signature under the prepared declaration
// and stores the signed PDF with her documents.
func (e actionEnv) signDeclaration(clientID, id, signatureData string) (AssignmentDeclaration, *actionError) {
	via, refusal := declarationSigner(e.Claims, clientID)
	if refusal != nil {
		return AssignmentDeclaration{}, refusal
	}
	signature, refusal := requireSignature(signatureData)
	if refusal != nil {
		return AssignmentDeclaration{}, refusal
	}
	if _, refusal := e.lockClient(clientID); refusal != nil {
		return AssignmentDeclaration{}, refusal
	}
	before, refusal := e.declaration(clientID, id)
	if refusal != nil {
		return AssignmentDeclaration{}, refusal
	}
	if !before.awaitsSignature() {
		return AssignmentDeclaration{}, refuse(http.StatusConflict, "assignment declaration is not open for a signature")
	}
	insured, _, err := e.clientInsured(clientID)
	if err != nil {
		return AssignmentDeclaration{}, refuse(http.StatusInternalServerError, "could not load client")
	}
	provider, err := e.letterhead()
	if err != nil {
		return AssignmentDeclaration{}, refuse(http.StatusInternalServerError, "could not load provider")
	}
	now := time.Now().In(time.Local)
	body, readable, err := pdf.AssignmentDeclarationPDF(provider, pdf.AssignmentDeclaration{
		Insured: insured, Text: before.Text, Signature: signaturePNG(signature),
		SignedOn: deDay(now), Place: signaturePlaces[via],
	})
	if err != nil {
		return AssignmentDeclaration{}, refuse(http.StatusInternalServerError, "could not render pdf")
	}
	if !readable {
		return AssignmentDeclaration{}, refuse(http.StatusBadRequest, "a signature is required")
	}
	if _, err := e.Q.Exec(e.Ctx, `
		WITH document AS (
			INSERT INTO client_documents (tenant_id, client_id, kind, content_type, filename, size_bytes, data, created_by)
			VALUES ($1,$2,'abtretung','application/pdf',$4,$5,$6,NULLIF($7,'')::uuid) RETURNING id)
		UPDATE assignment_declarations SET signed_at=$8, signed_via=$9, document_id=(SELECT id FROM document), updated_at=now()
		WHERE tenant_id=$1 AND id=$3`,
		e.Claims.TenantID, clientID, id, "Abtretung_"+assignmentBudgetNames[before.Budget]+"_"+now.Format(dayLayout)+".pdf",
		len(body), body, e.Claims.UserID, now, via); err != nil {
		return AssignmentDeclaration{}, refuse(http.StatusInternalServerError, "could not save the signature")
	}
	return e.declarationSaved(id, "sign", &before)
}

// downloadAssignmentDeclaration serves the document of a declaration, signed
// digitally or uploaded, to the client and those who edit clients.
func (s *Server) downloadAssignmentDeclaration(w http.ResponseWriter, r *http.Request) {
	e, clientID := s.env(r), chi.URLParam(r, "id")
	if _, refusal := declarationSigner(e.Claims, clientID); refusal != nil {
		refusal.write(w)
		return
	}
	if !mustUUID(clientID) {
		fail(w, http.StatusNotFound, "client not found")
		return
	}
	d, refusal := e.declaration(clientID, chi.URLParam(r, "declarationId"))
	if refusal != nil {
		refusal.write(w)
		return
	}
	var (
		contentType, filename string
		data                  []byte
	)
	if err := e.Q.QueryRow(e.Ctx, `SELECT content_type, filename, data FROM client_documents
		WHERE tenant_id=$1 AND client_id=$2 AND id=$3`, e.Claims.TenantID, clientID, d.DocumentID).
		Scan(&contentType, &filename, &data); err != nil {
		fail(w, http.StatusNotFound, "document not found")
		return
	}
	serveStoredFile(w, contentType, filename, data)
}

// deleteAssignmentDeclaration takes back a prepared declaration nobody signed.
func (s *Server) deleteAssignmentDeclaration(w http.ResponseWriter, r *http.Request) {
	e, clientID := s.env(r), chi.URLParam(r, "id")
	if _, refusal := e.lockClient(clientID); refusal != nil {
		refusal.write(w)
		return
	}
	d, refusal := e.declaration(clientID, chi.URLParam(r, "declarationId"))
	if refusal != nil {
		refusal.write(w)
		return
	}
	if !d.awaitsSignature() {
		fail(w, http.StatusConflict, "assignment declaration is not open for a signature")
		return
	}
	if _, err := e.Q.Exec(e.Ctx, `DELETE FROM assignment_declarations WHERE tenant_id=$1 AND id=$2 AND source='digital' AND signed_at IS NULL`,
		e.Claims.TenantID, d.ID); err != nil {
		fail(w, http.StatusInternalServerError, "could not save assignment declaration")
		return
	}
	e.audit("delete", "assignment_declaration", d.ID, d, nil)
	w.WriteHeader(http.StatusNoContent)
}
