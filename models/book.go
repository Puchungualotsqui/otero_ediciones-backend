package models

type BookDataBase struct {
	SimplifiedName string `json:"simplified_name"`
	Titulo         string `json:"titulo"`
	Autor          string `json:"autor"`
	NivelEducativo string `json:"nivel_educativo"`
	Materia        string `json:"materia"`
	Tipo           string `json:"tipo"`
	Idioma         string `json:"idioma"`
	Ilustraciones  string `json:"ilustraciones"`
	Genero         string `json:"genero"`
	Paginas        string `json:"paginas"`
	Tamano         string `json:"tamano"`
	DepositoLegal  string `json:"deposito_legal"`
	ISBN           string `json:"isbn"`
	Edad           string `json:"edad"`
	FichaDidactica string `json:"ficha_didactica"`
}

type BookResponse struct {
	Titulo         string `json:"titulo"`
	SimplifiedName string `json:"simplified_name"`
	TapaSmallURL   string `json:"tapa_small"`
}

type BookCompleteInfo struct {
	Titulo          string `json:"titulo"`
	TapaOriginalURL string `json:"tapa_original_url"`
	Autor           string `json:"autor"`
	Ilustraciones   string `json:"ilustraciones"`
	Materia         string `json:"materia"`
	NivelEducativo  string `json:"nivel_educativo"`
	Genero          string `json:"genero"`
	GuiaDidactica   string `json:"guia_didactica"`
	Tamano          string `json:"tamano"`
	Paginas         string `json:"paginas"`
	ISBN            string `json:"isbn"`
	DepositoLegal   string `json:"deposito_legal"`
	SinopsisURL     string `json:"descripcion"`
	Tipo            string `json:"tipo"`
	Idioma          string `json:"idioma"`
}

type MainPageInfo struct {
	Titulo string   `json:"titulo"`
	Libros []string `json:"libros"`
}

type HomeRowInfo struct {
	Titulo        string         `json:"titulo"`
	BookResponses []BookResponse `json:"book_responses"`
}
