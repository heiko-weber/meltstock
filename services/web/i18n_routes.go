package main

import (
	"embed"
	"net/http"
	"strings"
)

//go:embed static/i18n.js static/i18n/*.json
var translations embed.FS

func addI18nRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /i18n.js", func(w http.ResponseWriter, r *http.Request) {
		b, err := translations.ReadFile("static/i18n.js")
		if err != nil {
			http.Error(w, "not found", 404)
			return
		}
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(b)
	})
	mux.HandleFunc("GET /i18n/{file}", func(w http.ResponseWriter, r *http.Request) {
		lang := strings.TrimSuffix(strings.ToLower(r.PathValue("file")), ".json")
		if r.PathValue("file") != lang+".json" {
			http.NotFound(w, r)
			return
		}
		if lang != "de" && lang != "en" && lang != "fr" {
			http.NotFound(w, r)
			return
		}
		b, err := translations.ReadFile("static/i18n/" + lang + ".json")
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(b)
	})
}
