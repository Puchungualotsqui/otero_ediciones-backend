package handlers

import (
	"encoding/json"
	"net/http"

	"otero-ediciones/data"
	"otero-ediciones/models"
	"otero-ediciones/utils"
)

func BooksHomeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	var homeRows []models.HomeRowInfo

	for _, entry := range data.MainPagePersistentInfo {
		var books []models.BookResponse
		for _, name := range entry.Libros {
			book := data.GetBookBySimplifiedName(name)
			if book != nil {
				books = append(books, models.BookResponse{
					Titulo:         book.Titulo,
					SimplifiedName: book.SimplifiedName,
					TapaSmallURL:   utils.GetTapaSmallURL(book.SimplifiedName),
				})
			}
		}
		homeRows = append(homeRows, models.HomeRowInfo{
			Titulo:        entry.Titulo,
			BookResponses: books,
		})
	}

	json.NewEncoder(w).Encode(homeRows)
}
