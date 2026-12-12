// Package modelo define los datos de la tienda.
package modelo

import "time"

type Articulo struct {
	Codigo      int
	Nombre      string
	PrecioVenta float64
}

type Durable struct {
	Articulo // composición
	Stock    int
}

type Perecedero struct {
	Articulo
	Lotes []Lote // máximo dos
}

type Lote struct {
	ID               int
	Stock            int
	FechaVencimiento time.Time
}

type Pedido struct {
	FechaIngreso time.Time
	Detalles     []DetallePedido
}

type DetallePedido struct {
	CodigoArticulo   int
	Cantidad         int
	CostoUnitario    float64
	LoteID           int       // solo perecederos
	FechaVencimiento time.Time // solo perecederos
}

type Venta struct {
	Total      float64
	Detalles   []DetalleVenta
	FechaVenta time.Time
}

type DetalleVenta struct {
	CodigoArticulo int
	Cantidad       int
	Subtotal       float64
}
