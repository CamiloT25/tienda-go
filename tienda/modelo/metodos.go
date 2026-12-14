package modelo

import "errors"

//establece que metodods debe tener un tipo paar cumplir con un comportameinto
/*
ventajas de inventariable me permite implementar funciones generales, es decir mostra el stock para
cualquier tipod e articulo que cumpla con las funciones de la interfaz y la llamoa si

func MostrarStock(producto Inventariable){
....
}
MostrarStock(arroz), MostrarStock(leche): funciona para ambos pese a ser de diferentes tipos
*/
type Inventariable interface {
	Datos() Articulo
	Existencia() int
	Descontar(cantidad int) error
}

var errCantidad = errors.New("cantidad no válida o sin existencias")

// Datos devuelve código, nombre y precio.
func (a Articulo) Datos() Articulo { return a }

func (d Durable) Existencia() int { return d.Stock }

/*
cuando tenemso funciones de esta manera func (d durables); estamso diciendo,
que todo articulo durable cumple con esta funcion igual si es un puntero,
lo que significa que podemos invocar el metodo para cualquier durable, por ejemplo
Cantidad:=arroz.Existencia()
*/
func (p Perecedero) Existencia() int {
	total := 0
	// lo que iteramos aqui es el lote
	// recorremos todos los elementos en p.lotes(Id, stock, fecha de venc)
	//  de cada lote llamamos al stock y lo sumamos al total
	for _, lote := range p.Lotes {
		total += lote.Stock
	}
	return total
}

/*
esta funcion recibe un puntero, la razon por la que usamos un puntero
es que queremos modificar el stock real del producto, no una copia
*/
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
	//para desconatr los que s evenecen antes primero
	p.OrdenarLotes()
	for cantidad > 0 {
		if p.Lotes[0].Stock > cantidad {
			p.Lotes[0].Stock -= cantidad
			cantidad = 0
		} else {
			cantidad -= p.Lotes[0].Stock
			//crea un slice que comienza desde la posicion uno del slice anterior
			/*
				al entrar a esta condicion sabemos que el primer lote no tiene la cantidad suficente para descontar
				por eso descontamos de cantidad el stock del primer lote, y quitamos el primer lote del slice de lotes
				porque ya no hay existencias con ese nuemro de lote
			*/
			p.Lotes = p.Lotes[1:] // lote agotado: se quita
		}
	}
	return nil
}
