package main

import "fmt"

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

func NuevaTarea(Nombre string, ID int) Tarea {

	return Tarea{Nombre: Nombre, ID: ID, Estado: NoCompletada}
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

func (t *Tarea) CambiarNombreTarea(NuevoNombre string) {
	t.Nombre = NuevoNombre
}
