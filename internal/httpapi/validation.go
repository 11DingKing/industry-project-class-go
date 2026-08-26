package httpapi

import (
	"net/http"
	"strconv"
	"strings"
)

func pageParams(r *http.Request) (int, int) {
	limit := 20
	offset := 0
	if v, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && v > 0 && v <= 100 {
		limit = v
	}
	if v, err := strconv.Atoi(r.URL.Query().Get("offset")); err == nil && v >= 0 {
		offset = v
	}
	return limit, offset
}
func requireHeader(r *http.Request, name string) bool {
	return strings.TrimSpace(r.Header.Get(name)) != ""
}
func contentTypeJSON(r *http.Request) bool {
	return strings.HasPrefix(r.Header.Get("Content-Type"), "application/json")
}
func sanitizeText(v string, max int) string {
	v = strings.TrimSpace(v)
	if len(v) > max {
		return v[:max]
	}
	return v
}
