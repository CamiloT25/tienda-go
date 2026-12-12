package logica

import (
	"errors"
	"strings"

	"tienda/modelo"
)

// en indica si la venta es del periodo: "2026-12-12" (día),
// "2026-12" (mes) o "" (todas).
func en(v modelo.Venta, periodo string) bool {
	return strings.HasPrefix(v.FechaVenta.Format("2006-01-02"), periodo)
}

func (t *Tienda) TotalVentas(periodo string) float64 {
	total := 0.0
	for _, v := range t.Ventas {
		if en(v, periodo) {
			total += v.Total
		}
	}
	return total
}

// MasVendido devuelve el código y las unidades (0, 0 si no hay ventas).
func (t *Tienda) MasVendido(periodo string) (codigo, unidades int) {
	conteo := map[int]int{}
	for _, v := range t.Ventas {
		if en(v, periodo) {
			for _, d := range v.Detalles {
				conteo[d.CodigoArticulo] += d.Cantidad
			}
		}
	}
	for _, c := range t.Codigos() {
		if conteo[c] > unidades {
			codigo, unidades = c, conteo[c]
		}
	}
	return codigo, unidades
}

func (t *Tienda) LotesDe(codigo int) ([]modelo.Lote, error) {
	p, ok := t.Perecederos[codigo]
	if !ok {
		return nil, errors.New("no es un artículo perecedero registrado")
	}
	return p.Lotes, nil
}

type Ganancia struct {
	PrecioVenta, CostoPromedio, Margen, Total float64
	Vendidas                                  int
}

// GananciaDe compara lo cobrado con el costo promedio de compra.
func (t *Tienda) GananciaDe(codigo int) (Ganancia, error) {
	var g Ganancia
	a, err := t.Buscar(codigo)
	if err != nil {
		return g, err
	}
	compradas, costo := 0, 0.0
	for _, p := range t.Pedidos {
		for _, d := range p.Detalles {
			if d.CodigoArticulo == codigo {
				compradas += d.Cantidad
				costo += float64(d.Cantidad) * d.CostoUnitario
			}
		}
	}
	if compradas == 0 {
		return g, errors.New("aún no hay compras de ese artículo")
	}
	ingresos := 0.0
	for _, v := range t.Ventas {
		for _, d := range v.Detalles {
			if d.CodigoArticulo == codigo {
				g.Vendidas += d.Cantidad
				ingresos += d.Subtotal
			}
		}
	}
	g.PrecioVenta = a.Datos().PrecioVenta
	g.CostoPromedio = costo / float64(compradas)
	g.Margen = g.PrecioVenta - g.CostoPromedio
	g.Total = ingresos - float64(g.Vendidas)*g.CostoPromedio
	return g, nil
}
