package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPageParams(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/?limit=40&offset=5", nil)
	l, o := pageParams(r)
	if l != 40 || o != 5 {
		t.Fatal(l, o)
	}
	r = httptest.NewRequest(http.MethodGet, "/?limit=999&offset=-1", nil)
	l, o = pageParams(r)
	if l != 20 || o != 0 {
		t.Fatal(l, o)
	}
}
func TestHeadersAndSanitize(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/", nil)
	r.Header.Set("X-Test", "yes")
	r.Header.Set("Content-Type", "application/json; charset=utf-8")
	if !requireHeader(r, "X-Test") || !contentTypeJSON(r) {
		t.Fatal("headers")
	}
	if sanitizeText("  abc  ", 2) != "ab" {
		t.Fatal("sanitize")
	}
}
