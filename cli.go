package main

import (
	"fmt"
	"strconv"
)

type CLI struct {
	Almacen Almacen
}

func (c *CLI) Ejecutar(palabras []string) {
	switch palabras[0] {
	case "crear":
		c.Almacen.Cargar()
		id := c.Almacen.SiguienteID()
		tarea := NuevaTarea(palabras[1], id)
		c.Almacen.AgregarTarea(tarea)
		c.Almacen.Guardar()
		fmt.Println("Tarea creada con ID", id)

	case "editar":
		c.Almacen.Cargar()
		id, _ := strconv.Atoi(palabras[1])
		tarea := c.Almacen.BuscarTareaID(id)
		if tarea == nil {
			fmt.Println("No existe la tarea", id)
			return
		}
		tarea.CambiarNombreTarea(palabras[2])
		c.Almacen.Guardar()
		fmt.Println("Tarea", id, "editada")

	case "eliminar":
		c.Almacen.Cargar()
		id, _ := strconv.Atoi(palabras[1])
		if c.Almacen.EliminarTarea(id) {
			c.Almacen.Guardar()
			fmt.Println("Tarea", id, "eliminada")
		} else {
			fmt.Println("No existe la tarea", id)
		}

	case "empezar":
		c.Almacen.Cargar()
		id, _ := strconv.Atoi(palabras[1])
		tarea := c.Almacen.BuscarTareaID(id)
		if tarea == nil {
			fmt.Println("No existe la tarea", id)
			return
		}
		tarea.EmpezarTarea()
		c.Almacen.Guardar()
		fmt.Println("Tarea", id, "en proceso")

	case "terminar":
		c.Almacen.Cargar()
		id, _ := strconv.Atoi(palabras[1])
		tarea := c.Almacen.BuscarTareaID(id)
		if tarea == nil {
			fmt.Println("No existe la tarea", id)
			return
		}
		tarea.FinalizarTarea()
		c.Almacen.Guardar()
		fmt.Println("Tarea", id, "completada")

	case "pausar":
		c.Almacen.Cargar()
		id, _ := strconv.Atoi(palabras[1])
		tarea := c.Almacen.BuscarTareaID(id)
		if tarea == nil {
			fmt.Println("No existe la tarea", id)
			return
		}
		tarea.PausarTarea()
		c.Almacen.Guardar()
		fmt.Println("Tarea", id, "pausada")

	case "listar":
		c.Almacen.Cargar()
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

	case "ayuda":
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

	default:
		fmt.Println("Comando no reconocido:", palabras[0])
		fmt.Println("Escribe 'ayuda' para ver los comandos")
	}
}
