package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type CLI struct {
	Almacen Almacen
}

func (c *CLI) Ejecutar(palabras []string) {
	if len(palabras) == 0 {
		fmt.Println("No escribiste ningún comando.")
		c.mostrarAyuda()
		return
	}

	if err := c.Almacen.Cargar(); err != nil {
		fmt.Println("Error:", err)
		return
	}

	switch palabras[0] {
	case "crear":
		if len(palabras) < 2 {
			fmt.Println("Falta el nombre. Uso: crear \"nombre\"")
			return
		}
		nombre := strings.Join(palabras[1:], " ")
		id := c.Almacen.SiguienteID()
		tarea, err := NuevaTarea(nombre, id)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		c.Almacen.AgregarTarea(tarea)
		if c.guardar() {
			fmt.Println("Tarea creada con ID", tarea.ID)
		}

	case "editar":
		if len(palabras) < 3 {
			fmt.Println("Faltan datos. Uso: editar <id> \"nombre nuevo\"")
			return
		}
		tarea := c.buscarTarea(palabras)
		if tarea == nil {
			return
		}
		if err := tarea.CambiarNombreTarea(strings.Join(palabras[2:], " ")); err != nil {
			fmt.Println("Error:", err)
			return
		}
		if c.guardar() {
			fmt.Println("Tarea", tarea.ID, "editada")
		}

	case "eliminar":
		id, err := leerID(palabras)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		if !c.Almacen.EliminarTarea(id) {
			fmt.Println("No existe la tarea", id)
			return
		}
		if c.guardar() {
			fmt.Println("Tarea", id, "eliminada")
		}

	case "empezar":
		tarea := c.buscarTarea(palabras)
		if tarea == nil {
			return
		}
		tarea.EmpezarTarea()
		if c.guardar() {
			fmt.Println("Tarea", tarea.ID, "en proceso")
		}

	case "terminar":
		tarea := c.buscarTarea(palabras)
		if tarea == nil {
			return
		}
		tarea.FinalizarTarea()
		if c.guardar() {
			fmt.Println("Tarea", tarea.ID, "completada")
		}

	case "pausar":
		tarea := c.buscarTarea(palabras)
		if tarea == nil {
			return
		}
		tarea.PausarTarea()
		if c.guardar() {
			fmt.Println("Tarea", tarea.ID, "pausada")
		}

	case "listar":
		c.listar(palabras)

	case "ayuda":
		c.mostrarAyuda()

	default:
		fmt.Println("Comando no reconocido:", palabras[0])
		fmt.Println("Escribe 'ayuda' para ver los comandos")
	}
}

func leerID(palabras []string) (int, error) {
	if len(palabras) < 2 {
		return 0, errors.New("falta el id de la tarea")
	}
	id, err := strconv.Atoi(palabras[1])
	if err != nil {
		return 0, errors.New("el id debe ser un número, escribiste: " + palabras[1])
	}
	if id <= 0 {
		return 0, errors.New("el id debe ser mayor que cero")
	}
	return id, nil
}

func (c *CLI) buscarTarea(palabras []string) *Tarea {
	id, err := leerID(palabras)
	if err != nil {
		fmt.Println("Error:", err)
		return nil
	}
	tarea := c.Almacen.BuscarTareaID(id)
	if tarea == nil {
		fmt.Println("No existe la tarea", id)
	}
	return tarea
}

func (c *CLI) guardar() bool {
	if err := c.Almacen.Guardar(); err != nil {
		fmt.Println("Error:", err)
		return false
	}
	return true
}

func (c *CLI) listar(palabras []string) {
	tareas := c.Almacen.Tareas
	if len(palabras) > 1 {
		switch palabras[1] {
		case "pendientes":
			tareas = c.Almacen.Filtro(NoCompletada)
		case "haciendo":
			tareas = c.Almacen.Filtro(Procesando)
		case "hechas":
			tareas = c.Almacen.Filtro(Completada)
		default:
			fmt.Println("Filtro no reconocido. Usa: pendientes, haciendo o hechas")
			return
		}
	}
	if len(tareas) == 0 {
		fmt.Println("No hay tareas para mostrar")
		return
	}
	for i := range tareas {
		fmt.Printf("%d. ", i+1)
		tareas[i].imprimirTarea()
	}
}

func (c *CLI) mostrarAyuda() {
	fmt.Println("Comandos disponibles:")
	fmt.Println("  crear \"nombre\"            Crea una tarea nueva")
	fmt.Println("  editar <id> \"nombre\"      Cambia el nombre de una tarea")
	fmt.Println("  eliminar <id>             Borra una tarea")
	fmt.Println("  empezar <id>              Pasa la tarea a Procesando")
	fmt.Println("  terminar <id>             Pasa la tarea a Completada")
	fmt.Println("  pausar <id>               Regresa la tarea a No Completada")
	fmt.Println("  listar                    Muestra todas las tareas")
	fmt.Println("  listar pendientes         Muestra las tareas No Completadas")
	fmt.Println("  listar haciendo           Muestra las tareas en Procesando")
	fmt.Println("  listar hechas             Muestra las tareas Completadas")
	fmt.Println("  ayuda                     Muestra esta ayuda")
}
