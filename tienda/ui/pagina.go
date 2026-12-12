package ui

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
)

var pagina = template.Must(template.New("p").Parse(`<!doctype html>
<meta charset="utf-8"><title>Tienda de la esquina</title>
<style>body{font-family:sans-serif;max-width:760px;margin:auto;padding:16px}
input{width:110px;margin:2px}pre{background:#eee;color:#000;padding:8px}</style>
<h1>Tienda de la esquina</h1>
{{if .Msg}}<pre>{{.Msg}}</pre>{{end}}

<h2>Nuevo artículo</h2>
<form method="post" action="/articulo">
<input name="codigo" placeholder="Código" required>
<input name="nombre" placeholder="Nombre" required>
<input name="precio" placeholder="Precio venta" required>
<label><input type="checkbox" name="perecedero" style="width:auto">Perecedero</label>
<button>Registrar</button></form>

<h2>Pedido recibido</h2>
<form method="post" action="/pedido">
{{range .Filas}}<div><input name="codigo" placeholder="Código">
<input name="cantidad" placeholder="Cantidad">
<input name="costo" placeholder="Costo unitario">
<input name="lote" placeholder="Lote">
<input name="vence" type="date"></div>{{end}}
<button>Registrar pedido</button></form>

<h2>Venta</h2>
<form method="post" action="/venta">
{{range .Filas}}<div><input name="codigo" placeholder="Código">
<input name="cantidad" placeholder="Cantidad"></div>{{end}}
<button>Registrar venta</button></form>

<h2>Consultas</h2>
<form>
<input name="periodo" placeholder="2026-12 o día" title="Vacío = todo">
<button name="ver" value="ventas">Total y más vendido</button><br>
<input name="codigo" placeholder="Código">
<button name="ver" value="lotes">Lotes</button>
<button name="ver" value="ganancia">Ganancia</button></form>
{{if .Consulta}}<pre>{{.Consulta}}</pre>{{end}}

<h2>Inventario</h2>
<pre>{{.Inventario}}</pre>`))

func (s *servidor) inicio(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	inventario := ""
	for _, c := range s.t.Codigos() {
		a, _ := s.t.Buscar(c)
		d := a.Datos()
		inventario += fmt.Sprintf("%d  %s  $%.2f  existencia: %d\n", d.Codigo, d.Nombre, d.PrecioVenta, a.Existencia())
	}
	pagina.Execute(w, map[string]any{
		"Msg":        r.URL.Query().Get("msg"),
		"Consulta":   s.consulta(r),
		"Inventario": inventario,
		"Filas":      make([]int, 4), // cuatro filas por formulario
	})
}

// consulta arma el texto según el botón pulsado.
func (s *servidor) consulta(r *http.Request) string {
	q := r.URL.Query()
	ver := q.Get("ver")
	if ver == "" {
		return ""
	}
	if ver == "ventas" {
		periodo := q.Get("periodo")
		texto := fmt.Sprintf("Total vendido: $%.2f\n", s.t.TotalVentas(periodo))
		if c, n := s.t.MasVendido(periodo); n > 0 {
			a, _ := s.t.Buscar(c)
			texto += fmt.Sprintf("Más vendido: %s (%d unidades)", a.Datos().Nombre, n)
		}
		return texto
	}
	codigo, err := strconv.Atoi(q.Get("codigo"))
	if err != nil {
		return "Escriba un código válido"
	}
	if ver == "lotes" {
		lotes, err := s.t.LotesDe(codigo)
		if err != nil {
			return err.Error()
		}
		texto := fmt.Sprintf("Lotes: %d\n", len(lotes))
		for _, l := range lotes {
			texto += fmt.Sprintf("Lote %d: %d unidades, vence %s\n", l.ID, l.Stock, l.FechaVencimiento.Format("2006-01-02"))
		}
		return texto
	}
	g, err := s.t.GananciaDe(codigo)
	if err != nil {
		return err.Error()
	}
	return fmt.Sprintf("Precio de venta: $%.2f\nCosto promedio: $%.2f\nMargen por unidad: $%.2f\nVendidas: %d\nGanancia: $%.2f",
		g.PrecioVenta, g.CostoPromedio, g.Margen, g.Vendidas, g.Total)
}
