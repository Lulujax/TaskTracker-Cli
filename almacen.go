package main

import (
	"encoding/json"
	"errors"
	"os"
)

const ArchivoTareas = "Tareas.json"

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

func (a Almacen) Guardar() error {
	datos, err := json.MarshalIndent(a, "", "  ")
	if err != nil {
		return errors.New("no se pudieron preparar las tareas para guardarlas")
	}
	if err := os.WriteFile(ArchivoTareas, datos, 0644); err != nil {
		return errors.New("no se pudo escribir el archivo " + ArchivoTareas)
	}
	return nil
}

func (a *Almacen) Cargar() error {
	datos, err := os.ReadFile(ArchivoTareas)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return errors.New("no se pudo leer el archivo " + ArchivoTareas)
	}
	if err := json.Unmarshal(datos, a); err != nil {
		return errors.New("el archivo " + ArchivoTareas + " está dañado")
	}
	return nil
}
