package ui

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
)

var pagina = template.Must(template.New("p").Parse(`<!doctype html>
<meta charset="utf-8"><title>Tienda de la esquina</title>
<meta name="viewport" content="width=device-width, initial-scale=1">
<style>
*{box-sizing:border-box}
body{font-family:"Segoe UI",sans-serif;background:#f3f5f4;color:#1f2a24;max-width:820px;margin:auto;padding:24px 16px}
h1{background:#1f6f50;color:#fff;margin:0 0 20px;padding:18px 20px;border-radius:10px;font-size:24px}
h2{margin:0 0 12px;font-size:17px;color:#1f6f50}
section{background:#fff;border:1px solid #dde3e0;border-radius:10px;padding:18px 20px;margin-bottom:16px}
input{font:inherit;width:140px;margin:3px;padding:7px 10px;border:1px solid #c5cec9;border-radius:6px}
input:focus{outline:2px solid #1f6f50;border-color:transparent}
input[type=checkbox]{width:auto}
button{font:inherit;margin:6px 3px;padding:8px 16px;background:#1f6f50;color:#fff;border:0;border-radius:6px;cursor:pointer}
button:hover{background:#185a40}
pre{font-family:Consolas,monospace;background:#eef4f1;border-left:4px solid #1f6f50;padding:10px 14px;border-radius:6px;white-space:pre-wrap}
</style>
<h1>Tienda de la esquina</h1>
{{if .Msg}}<pre>{{.Msg}}</pre>{{end}}

<section><h2>Nuevo artículo</h2>
<form method="post" action="/articulo">
<input name="codigo" placeholder="Código" required>
<input name="nombre" placeholder="Nombre" required>
<input name="precio" placeholder="Precio venta" required>
<label><input type="checkbox" name="perecedero" style="width:auto">Perecedero</label>
<button>Registrar</button></form>

</section>

<section><h2>Pedido recibido</h2>
<form method="post" action="/pedido">
{{range .Filas}}<div><input name="codigo" placeholder="Código">
<input name="cantidad" placeholder="Cantidad">
<input name="costo" placeholder="Costo unitario">
<input name="lote" placeholder="Lote">
<input name="vence" type="date"></div>{{end}}
<button>Registrar pedido</button></form>

</section>

<section><h2>Venta</h2>
<form method="post" action="/venta">
{{range .Filas}}<div><input name="codigo" placeholder="Código">
<input name="cantidad" placeholder="Cantidad"></div>{{end}}
<button>Registrar venta</button></form>

</section>

<section><h2>Consultas</h2>
<form>
<input name="periodo" placeholder="2026-12 o día" title="Vacío = todo">
<button name="ver" value="ventas">Total y más vendido</button><br>
<input name="codigo" placeholder="Código">
<button name="ver" value="lotes">Lotes</button>
<button name="ver" value="ganancia">Ganancia</button></form>
{{if .Consulta}}<pre>{{.Consulta}}</pre>{{end}}

</section>

<section><h2>Inventario</h2>
<pre>{{.Inventario}}</pre>
</section>`))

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
