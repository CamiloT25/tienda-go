// Package datos guarda y carga la tienda en un archivo JSON.
package datos

import (
	"encoding/json"
	"errors"
	"os"

	"tienda/logica"
)

func Guardar(t *logica.Tienda, ruta string) error {
	contenido, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(ruta, contenido, 0644)
}

func Cargar(ruta string) (*logica.Tienda, error) {
	t := logica.NuevaTienda()
	contenido, err := os.ReadFile(ruta)
	if errors.Is(err, os.ErrNotExist) {
		return t, nil // primera vez
	}
	if err != nil {
		return nil, err
	}
	return t, json.Unmarshal(contenido, t)
}
