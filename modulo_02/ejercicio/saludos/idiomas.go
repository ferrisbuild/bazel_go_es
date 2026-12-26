package saludos

func plantilla(idioma string) string {
	switch idioma {
	case "en":
		return "Hello"
	case "fr":
		return "Bonjour"
	}
	return "Hola"
}
