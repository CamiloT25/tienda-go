// Package logica tiene las reglas del negocio.
package logica

import (
	"errors"
	"fmt"
	"sort"

	"tienda/modelo"
)

type Tienda struct {
	Durables    map[int]*modelo.Durable // la clave es el código
	Perecederos map[int]*modelo.Perecedero
	Pedidos     []modelo.Pedido
	Ventas      []modelo.Venta
}

func NuevaTienda() *Tienda {
	return &Tienda{
		Durables:    map[int]*modelo.Durable{},
		Perecederos: map[int]*modelo.Perecedero{},
	}
}

// Buscar devuelve el artículo, sea del tipo que sea.
func (t *Tienda) Buscar(codigo int) (modelo.Inventariable, error) {
	if d, ok := t.Durables[codigo]; ok {
		return d, nil
	}
	if p, ok := t.Perecederos[codigo]; ok {
		return p, nil
	}
	return nil, fmt.Errorf("no existe el artículo %d", codigo)
}

func (t *Tienda) RegistrarArticulo(a modelo.Articulo, perecedero bool) error {
	if a.Codigo <= 0 || a.Nombre == "" || a.PrecioVenta <= 0 {
		return errors.New("datos del artículo incompletos")
	}
	if _, err := t.Buscar(a.Codigo); err == nil {
		return errors.New("ese código ya existe")
	}
	if perecedero {
		t.Perecederos[a.Codigo] = &modelo.Perecedero{Articulo: a}
	} else {
		t.Durables[a.Codigo] = &modelo.Durable{Articulo: a}
	}
	return nil
}

// Codigos devuelve todos los códigos en orden.
func (t *Tienda) Codigos() []int {
	var codigos []int
	for c := range t.Durables {
		codigos = append(codigos, c)
	}
	for c := range t.Perecederos {
		codigos = append(codigos, c)
	}
	sort.Ints(codigos)
	return codigos
}
