package main

import (
	"fmt"
	"os"
)

func main() {
	nombre := "mundo"
	if len(os.Args) > 1 {
		nombre = os.Args[1]
	}
	fmt.Println(saludo(nombre))
}
