package main

import (
	"log"
	"net/http"

	"otero-ediciones/data"
	"otero-ediciones/handlers"
)

func main() {
	var err error
	data.PersistentInfo, err = data.LoadBooksFromCSV("books.tsv")
	if err != nil {
		log.Fatal("Failed to load books:", err)
	}
	log.Printf("Loaded %d books into memory.\n", len(data.PersistentInfo))

	data.MainPagePersistentInfo, err = data.LoadMainInfoJson("frontpage_categories.json")
	if err != nil {
		log.Fatal("Failed to load categories:", err)
	}
	log.Printf("Loaded %d categories.\n", len(data.MainPagePersistentInfo))

	http.HandleFunc("/home", handlers.BooksHomeHandler)
	http.HandleFunc("/catalogo", handlers.BooksCatalogoHandler)
	http.HandleFunc("/catalogo/", handlers.BookHandler)
	http.HandleFunc("/sitemap.xml", handlers.SitemapHandler)

	log.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
