package main

import (
	"errors"
	"fmt"
	"strings"
)

const (
	Completada   = "Completada"
	Procesando   = "Procesando"
	NoCompletada = "No Completada"
)

type Tarea struct {
	Nombre string
	ID     int
	Estado string
}

func validarNombre(nombre string) (string, error) {
	nombreLimpio := strings.TrimSpace(nombre)
	if nombreLimpio == "" {
		return "", errors.New("el nombre de la tarea no puede estar vacío")
	}
	return nombreLimpio, nil
}

func NuevaTarea(Nombre string, ID int) (Tarea, error) {
	nombreLimpio, err := validarNombre(Nombre)
	if err != nil {
		return Tarea{}, err
	}
	if ID <= 0 {
		return Tarea{}, errors.New("el id de la tarea debe ser mayor que cero")
	}
	return Tarea{Nombre: nombreLimpio, ID: ID, Estado: NoCompletada}, nil
}

func (t Tarea) imprimirTarea() {

	fmt.Printf("Tarea: %s, ID: %d, Estado: %s\n", t.Nombre, t.ID, t.Estado)

}

func (t *Tarea) EmpezarTarea() {
	t.Estado = Procesando
}

func (t *Tarea) FinalizarTarea() {
	t.Estado = Completada

}

func (t *Tarea) PausarTarea() {
	t.Estado = NoCompletada
}

func (t *Tarea) CambiarNombreTarea(NuevoNombre string) error {
	nombreLimpio, err := validarNombre(NuevoNombre)
	if err != nil {
		return err
	}
	t.Nombre = nombreLimpio
	return nil
}
