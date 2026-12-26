package main

import (
	"fmt"
	"os"

	"ejemplo.com/curso/saludos"
	"rsc.io/quote"
)

func main() {
	nombre, idioma := "mundo", "es"
	if len(os.Args) > 1 {
		nombre = os.Args[1]
	}
	if len(os.Args) > 2 {
		idioma = os.Args[2]
	}
	fmt.Println(saludos.Para(nombre, idioma))
	fmt.Println(quote.Go())
}
