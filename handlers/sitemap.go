package handlers

import (
	"fmt"
	"net/http"
	"time"

	"otero-ediciones/data"
)

func SitemapHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/xml")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	baseURL := "https://oteroediciones.com"

	fmt.Fprint(w, `<?xml version="1.0" encoding="UTF-8"?>`)
	fmt.Fprint(w, `<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`)

	// static pages
	writeURL(w, baseURL+"/")
	writeURL(w, baseURL+"/catalogo")
	writeURL(w, baseURL+"/historia")

	// dynamic book pages
	for _, book := range data.PersistentInfo {
		writeURL(w, baseURL+"/catalogo/"+book.SimplifiedName)
	}

	fmt.Fprint(w, "</urlset>")
}

func writeURL(w http.ResponseWriter, loc string) {
	now := time.Now().Format("2006-01-02")
	fmt.Fprintf(w, "<url><loc>%s</loc><lastmod>%s</lastmod><changefreq>weekly</changefreq><priority>0.8</priority></url>", loc, now)
}
