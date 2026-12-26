// Package horario elige el saludo según la hora del día.
package horario

func Saludo(hora int) string {
	switch {
	case hora < 12:
		return "Buenos días"
	case hora < 20:
		return "Buenas tardes"
	default:
		return "Buenas noches"
	}
}
