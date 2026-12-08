package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) > 1 {
		c := CLI{}
		c.Ejecutar(os.Args[1:])
		return
	}
	modoMenu()
}

func modoMenu() {
	fmt.Println("Task Tracker. Escribe 'ayuda' para ver los comandos o 'salir' para cerrar.")
	lector := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("> ")
		if !lector.Scan() {
			return
		}
		palabras := separarPalabras(lector.Text())
		if len(palabras) == 0 {
			continue
		}
		if palabras[0] == "salir" {
			return
		}
		c := CLI{}
		c.Ejecutar(palabras)
	}
}

func separarPalabras(linea string) []string {
	var palabras []string
	var actual strings.Builder
	dentroDeComillas := false
	hayPalabra := false
	for _, letra := range linea {
		switch {
		case letra == '"':
			dentroDeComillas = !dentroDeComillas
			hayPalabra = true
		case letra == ' ' && !dentroDeComillas:
			if hayPalabra {
				palabras = append(palabras, actual.String())
				actual.Reset()
				hayPalabra = false
			}
		default:
			actual.WriteRune(letra)
			hayPalabra = true
		}
	}
	if hayPalabra {
		palabras = append(palabras, actual.String())
	}
	return palabras
}
