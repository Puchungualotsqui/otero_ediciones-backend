package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"otero-ediciones/data"
	"otero-ediciones/models"
	"otero-ediciones/utils"
)

// BooksCatalogoHandler handles /catalogo? queries with filters
func BooksCatalogoHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	query := r.URL.Query()

	niveles := parseCSVQuery(query.Get("nivel"))
	materias := parseCSVQuery(query.Get("materia"))
	tipos := parseCSVQuery(query.Get("tipo"))
	idiomas := parseCSVQuery(query.Get("idioma"))

	busqueda := query.Get("busqueda")

	startIndex, _ := strconv.ParseInt(query.Get("startIndex"), 10, 16)

	// Fetch filtered books
	books := getBooksInfo(niveles, materias, tipos, idiomas, busqueda, int16(startIndex))

	json.NewEncoder(w).Encode(books)
}

// --- Helpers ---

func parseCSVQuery(raw string) []string {
	if raw == "" {
		return nil
	}
	return strings.Split(raw, ",")
}

// getBooksInfo filters books by all query parameters
func getBooksInfo(niveles, materias, tipos, idiomas []string, busqueda string, startIndex int16) []*models.BookResponse {
	var results []*models.BookResponse

	if startIndex < 0 {
		startIndex = 0
	}

	var matched int16 = 0
	for _, book := range data.PersistentInfo {
		if !matchAny(book.NivelEducativo, niveles) {
			continue
		}
		if !matchAny(book.Materia, materias) {
			continue
		}
		if !matchAny(book.Tipo, tipos) {
			continue
		}
		if !matchAny(book.Idioma, idiomas) {
			continue
		}
		if busqueda != "" && !(strings.Contains(strings.ToLower(book.Titulo), strings.ToLower(busqueda)) ||
			strings.Contains(strings.ToLower(book.Autor), strings.ToLower(busqueda))) {
			continue
		}

		if matched < startIndex {
			matched++
			continue
		}

		if len(results) >= 9 {
			break
		}

		results = append(results, &models.BookResponse{
			Titulo:         book.Titulo,
			SimplifiedName: book.SimplifiedName,
			TapaSmallURL:   utils.GetTapaSmallURL(book.SimplifiedName),
		})
	}

	return results
}

// matchAny checks if value matches any option in list
func matchAny(value string, options []string) bool {
	value = strings.ToLower(strings.TrimSpace(value))

	if len(options) == 0 {
		return true
	}
	for _, opt := range options {
		opt = strings.ToLower(strings.TrimSpace(opt))
		if opt == value {
			return true
		}
	}
	return false
}
