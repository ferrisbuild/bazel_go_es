package main

import (
	"fmt"
	"os"

	"ejemplo.com/curso/saludos"
	"ejemplo.com/curso/saludos/horario"
)

func main() {
	nombre := "mundo"
	if len(os.Args) > 1 {
		nombre = os.Args[1]
	}
	fmt.Println(saludos.Despedida(nombre))
	fmt.Println(horario.Saludo(21) + ".")
}
