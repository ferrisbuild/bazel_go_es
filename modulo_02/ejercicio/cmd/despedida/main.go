package main

import (
	"fmt"
	"os"

	"ejemplo.com/curso/saludos"
)

func main() {
	nombre := "mundo"
	if len(os.Args) > 1 {
		nombre = os.Args[1]
	}
	fmt.Println(saludos.Despedida(nombre))
}
