package api

import (
	"net/http"

	"matthias/api/internal/postcode"
)

type postcodeLookupRequest struct {
	PLZ string `json:"plz"`
}

// lookupPostcode answers the places of a postal code from the embedded list.
// The code arrives in the body: web server and request logger record paths,
// not bodies. The request changes nothing, so it leaves no audit entry.
func (s *Server) lookupPostcode(w http.ResponseWriter, r *http.Request) {
	var req postcodeLookupRequest
	if err := decode(r, &req); err != nil {
		failValidation(w, fieldErrors{"plz": "invalid"})
		return
	}
	if !postcode.Valid(req.PLZ) {
		failValidation(w, fieldErrors{"plz": "invalid"})
		return
	}
	markReplayed(r.Context())
	places := postcode.Lookup(req.PLZ)
	if places == nil {
		places = []string{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"plz": req.PLZ, "places": places})
}
