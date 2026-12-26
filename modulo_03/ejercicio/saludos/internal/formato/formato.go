package formato

import "strings"

func Frase(plantilla, nombre string) string {
	return plantilla + ", " + Capitalizar(nombre) + "."
}

func Capitalizar(palabra string) string {
	if palabra == "" {
		return palabra
	}
	return strings.ToUpper(palabra[:1]) + palabra[1:]
}
