package main

import (
	"encoding/json"
	"os"
)

type Almacen struct {
	UltimoID int
	Tareas   []Tarea
}

func (a *Almacen) SiguienteID() int {
	a.UltimoID = a.UltimoID + 1
	return a.UltimoID
}

func (a *Almacen) AgregarTarea(t Tarea) {
	a.Tareas = append(a.Tareas, t)

}

func (a *Almacen) BuscarTareaID(ID int) *Tarea {
	for i := range a.Tareas {
		if a.Tareas[i].ID == ID {
			return &a.Tareas[i]
		}

	}
	return nil
}

func (a *Almacen) EliminarTarea(ID int) bool {
	for i := range a.Tareas {
		if a.Tareas[i].ID == ID {
			a.Tareas = append(a.Tareas[:i], a.Tareas[i+1:]...)
			return true
		}
	}
	return false
}

func (a Almacen) Filtro(Estado string) []Tarea {
	var TareasFiltradas []Tarea
	for i := range a.Tareas {
		if a.Tareas[i].Estado == Estado {
			TareasFiltradas = append(TareasFiltradas, a.Tareas[i])
		}
	}
	return TareasFiltradas
}

func (a Almacen) Guardar() {
	datos, _ := json.MarshalIndent(a, "", "  ")
	os.WriteFile("Tareas.json", datos, 0644)
}

func (a *Almacen) Cargar() {
	datos, err := os.ReadFile("Tareas.json")
	if err != nil {
		return
	}
	json.Unmarshal(datos, a)
}
