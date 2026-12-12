package logica

import (
	"errors"
	"time"

	"tienda/modelo"
)

// RegistrarPedido ingresa todas las líneas o ninguna.
func (t *Tienda) RegistrarPedido(detalles []modelo.DetallePedido) error {
	if len(detalles) == 0 {
		return errors.New("el pedido está vacío")
	}
	b := borrador{}
	for _, d := range detalles {
		a, err := t.copia(b, d.CodigoArticulo)
		if err != nil {
			return err
		}
		if d.CostoUnitario <= 0 {
			return errors.New("el costo debe ser mayor que cero")
		}
		switch v := a.(type) {
		case *modelo.Durable:
			err = v.Ingresar(d.Cantidad)
		case *modelo.Perecedero:
			if d.LoteID <= 0 || d.FechaVencimiento.IsZero() {
				return errors.New("falta el lote o la fecha de vencimiento")
			}
			err = v.Ingresar(modelo.Lote{ID: d.LoteID, Stock: d.Cantidad, FechaVencimiento: d.FechaVencimiento})
		}
		if err != nil {
			return err
		}
	}
	t.confirmar(b)
	t.Pedidos = append(t.Pedidos, modelo.Pedido{FechaIngreso: time.Now(), Detalles: detalles})
	return nil
}

// RegistrarVenta descuenta y calcula subtotales y total.
func (t *Tienda) RegistrarVenta(detalles []modelo.DetalleVenta) (modelo.Venta, error) {
	venta := modelo.Venta{FechaVenta: time.Now()}
	if len(detalles) == 0 {
		return venta, errors.New("la venta está vacía")
	}
	b := borrador{}
	for _, d := range detalles {
		a, err := t.copia(b, d.CodigoArticulo)
		if err != nil {
			return venta, err
		}
		if err := a.Descontar(d.Cantidad); err != nil {
			return venta, err
		}
		d.Subtotal = float64(d.Cantidad) * a.Datos().PrecioVenta
		venta.Total += d.Subtotal
		venta.Detalles = append(venta.Detalles, d)
	}
	t.confirmar(b)
	t.Ventas = append(t.Ventas, venta)
	return venta, nil
}
