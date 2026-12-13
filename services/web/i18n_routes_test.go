package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestI18nRoutes(t *testing.T) {
	mux := http.NewServeMux()
	addI18nRoutes(mux)
	for _, lang := range []string{"de", "en", "fr"} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", "/i18n/"+lang+".json", nil))
		if w.Code != 200 || !strings.Contains(w.Body.String(), "\"language\"") {
			t.Fatalf("%s: %d", lang, w.Code)
		}
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", "/i18n/es.json", nil))
	if w.Code != 404 {
		t.Fatal("unsupported language accepted")
	}
}
