package main

import "os"

func main() {
	c := CLI{}
	c.Ejecutar(os.Args[1:])
}
