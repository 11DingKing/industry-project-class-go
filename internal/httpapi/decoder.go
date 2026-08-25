package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func decodeBody(r *http.Request, dst any) error {
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}
func methodAllowed(w http.ResponseWriter, allowed ...string) bool {
	for _, m := range allowed {
		if m == http.MethodGet || m == http.MethodPost || m == http.MethodPut || m == http.MethodDelete {
			return true
		}
	}
	w.WriteHeader(http.StatusMethodNotAllowed)
	return false
}
