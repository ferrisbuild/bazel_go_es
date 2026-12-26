package saludos

import "ejemplo.com/curso/saludos/internal/formato"

func Para(nombre, idioma string) string {
	return formato.Frase(plantilla(idioma), nombre)
}

func Despedida(nombre string) string {
	return formato.Frase("Hasta luego", nombre)
}
