package utils

import "fmt"

func GetTapaSmallURL(name string) string {
	return fmt.Sprintf("https://otero-ediciones.s3.amazonaws.com/tapas/small/%s-tapa.jpg", name)
}

func GetTapaOriginalURL(name string) string {
	return fmt.Sprintf("https://otero-ediciones.s3.amazonaws.com/tapas/originals/%s-tapa.jpg", name)
}

func GetSinopsisURL(name string) string {
	return fmt.Sprintf("https://otero-ediciones.s3.amazonaws.com/sinopsis/%s.txt", name)
}
