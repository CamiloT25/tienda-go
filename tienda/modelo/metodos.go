package modelo

import "errors"

// Inventariable es lo que todo artículo sabe hacer.
type Inventariable interface {
	Datos() Articulo
	Existencia() int
	Descontar(cantidad int) error
}

var errCantidad = errors.New("cantidad no válida o sin existencias")

// Datos devuelve código, nombre y precio.
func (a Articulo) Datos() Articulo { return a }

func (d Durable) Existencia() int { return d.Stock }

// Existencia suma las unidades de los lotes.
func (p Perecedero) Existencia() int {
	total := 0
	for _, lote := range p.Lotes {
		total += lote.Stock
	}
	return total
}

func (d *Durable) Ingresar(cantidad int) error {
	if cantidad <= 0 {
		return errCantidad
	}
	d.Stock += cantidad
	return nil
}

// Ingresar suma a un lote existente o agrega uno nuevo.
func (p *Perecedero) Ingresar(nuevo Lote) error {
	if nuevo.Stock <= 0 {
		return errCantidad
	}
	for i := range p.Lotes {
		if p.Lotes[i].ID == nuevo.ID {
			if !p.Lotes[i].FechaVencimiento.Equal(nuevo.FechaVencimiento) {
				return errors.New("el lote ya existe con otra fecha")
			}
			p.Lotes[i].Stock += nuevo.Stock
			return nil
		}
	}
	if len(p.Lotes) >= 2 {
		return errors.New("el artículo ya tiene dos lotes")
	}
	p.Lotes = append(p.Lotes, nuevo)
	p.OrdenarLotes()
	return nil
}

// OrdenarLotes deja de primero el lote que vence antes.
func (p *Perecedero) OrdenarLotes() {
	if len(p.Lotes) == 2 && p.Lotes[1].FechaVencimiento.Before(p.Lotes[0].FechaVencimiento) {
		p.Lotes[0], p.Lotes[1] = p.Lotes[1], p.Lotes[0]
	}
}

func (d *Durable) Descontar(cantidad int) error {
	if cantidad <= 0 || cantidad > d.Stock {
		return errCantidad
	}
	d.Stock -= cantidad
	return nil
}

// Descontar vende primero del lote que vence antes.
func (p *Perecedero) Descontar(cantidad int) error {
	if cantidad <= 0 || cantidad > p.Existencia() {
		return errCantidad
	}
	p.OrdenarLotes()
	for cantidad > 0 {
		if p.Lotes[0].Stock > cantidad {
			p.Lotes[0].Stock -= cantidad
			cantidad = 0
		} else {
			cantidad -= p.Lotes[0].Stock
			p.Lotes = p.Lotes[1:] // lote agotado: se quita
		}
	}
	return nil
}
