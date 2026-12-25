package data

import (
	"encoding/csv"
	"encoding/json"
	"io"
	"os"
	"otero-ediciones/models"
)

func LoadBooksFromCSV(path string) ([]models.BookDataBase, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.Read() // skip header

	var books []models.BookDataBase
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		books = append(books, models.BookDataBase{
			SimplifiedName: record[0],
			Titulo:         record[1],
			Autor:          record[2],
			NivelEducativo: record[3],
			Materia:        record[4],
			Tipo:           record[5],
			Idioma:         record[6],
			Ilustraciones:  record[7],
			Genero:         record[8],
			Paginas:        record[9],
			Tamano:         record[10],
			DepositoLegal:  record[11],
			ISBN:           record[12],
			Edad:           record[13],
			FichaDidactica: record[14],
		})
	}

	return books, nil
}

func LoadMainInfoJson(path string) ([]models.MainPageInfo, error) {
	var entries []models.MainPageInfo
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(data, &entries)
	if err != nil {
		return nil, err
	}
	return entries, nil
}
