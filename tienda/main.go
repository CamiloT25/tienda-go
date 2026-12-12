package main

import (
	"log"

	"tienda/datos"
	"tienda/ui"
)

func main() {
	const archivo = "tienda.json"
	t, err := datos.Cargar(archivo) // recupera lo guardado
	if err != nil {
		log.Fatal(err)
	}
	ui.Iniciar(t, archivo)
}
