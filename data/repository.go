package data

import "otero-ediciones/models"

var PersistentInfo []models.BookDataBase
var MainPagePersistentInfo []models.MainPageInfo

func GetBookBySimplifiedName(name string) *models.BookDataBase {
	for _, book := range PersistentInfo {
		if book.SimplifiedName == name {
			return &book
		}
	}
	return nil
}
