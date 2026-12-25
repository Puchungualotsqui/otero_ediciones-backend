package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"otero-ediciones/data"
	"otero-ediciones/models"
	"otero-ediciones/utils"
)

// BookHandler handles /catalogo/{simplifiedName}
func BookHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	// extract simplified name from path
	path := strings.TrimPrefix(r.URL.Path, "/catalogo/")
	if path == "" || strings.Contains(path, "/") {
		http.NotFound(w, r)
		return
	}

	simplifiedName := path
	book := getBookFullInfo(simplifiedName)

	if book.Titulo == "" {
		http.NotFound(w, r)
		return
	}

	json.NewEncoder(w).Encode(book)
}

// --- Helpers ---

// getBookFullInfo builds a BookCompleteInfo for a given simplifiedName
func getBookFullInfo(simplifiedName string) models.BookCompleteInfo {
	var result models.BookCompleteInfo

	for _, book := range data.PersistentInfo {
		if book.SimplifiedName == simplifiedName {
			result.Titulo = book.Titulo
			result.TapaOriginalURL = utils.GetTapaOriginalURL(book.SimplifiedName)
			result.Autor = book.Autor
			result.Ilustraciones = book.Ilustraciones
			result.Materia = book.Materia
			result.NivelEducativo = book.NivelEducativo
			result.Genero = book.Genero
			result.GuiaDidactica = book.FichaDidactica
			result.Tamano = book.Tamano
			result.Paginas = book.Paginas
			result.ISBN = book.ISBN
			result.DepositoLegal = book.DepositoLegal
			result.Tipo = book.Tipo
			result.Idioma = book.Idioma

			if book.Tipo != "TEXTO_EDUCATIVO" {
				result.SinopsisURL = utils.GetSinopsisURL(simplifiedName)
			}
			break
		}
	}
	return result
}
