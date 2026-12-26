package main

import (
	"fmt"
	"os"
)

func directorioDelUsuario() string {
	if dir := os.Getenv("BUILD_WORKING_DIRECTORY"); dir != "" {
		return dir
	}
	dir, _ := os.Getwd()
	return dir
}

func main() {
	dir, _ := os.Getwd()
	fmt.Println("os.Getwd():", dir)
	fmt.Println("directorioDelUsuario():", directorioDelUsuario())
	if len(os.Args) > 1 && os.Args[1] == "panic" {
		panic("a propósito")
	}
}
