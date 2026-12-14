// Package ui es la interfaz gráfica en el navegador (solo librería estándar).
package ui

import (
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"tienda/datos"
	"tienda/logica"
	"tienda/modelo"
)

type servidor struct {
	t       *logica.Tienda
	archivo string
	mu      sync.Mutex // atiende una petición a la vez
}

// Iniciar abre el servidor local.
func Iniciar(t *logica.Tienda, archivo string) {
	s := &servidor{t: t, archivo: archivo}
	http.HandleFunc("/", s.inicio)
	http.HandleFunc("/articulo", s.accion(s.articulo))
	http.HandleFunc("/pedido", s.accion(s.pedido))
	http.HandleFunc("/venta", s.accion(s.venta))
	fmt.Println("Abra http://localhost:8080 en el navegador")
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", nil))
}

// accion ejecuta una operación, guarda y vuelve al inicio con un mensaje.
func (s *servidor) accion(f func(*http.Request) (string, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		if r.Method != http.MethodPost {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		r.ParseForm()
		msg, err := f(r)
		if err == nil {
			err = datos.Guardar(s.t, s.archivo)
		}
		if err != nil {
			msg = "Error: " + err.Error()
			// deshace lo que quedó a medias: vuelve a lo último guardado
			if anterior, e := datos.Cargar(s.archivo); e == nil {
				s.t = anterior
			}
		}
		http.Redirect(w, r, "/?msg="+url.QueryEscape(msg), http.StatusSeeOther)
	}
}

func (s *servidor) articulo(r *http.Request) (string, error) {
	codigo, err := strconv.Atoi(r.FormValue("codigo"))
	if err != nil {
		return "", fmt.Errorf("código no válido")
	}
	precio, err := strconv.ParseFloat(r.FormValue("precio"), 64)
	if err != nil {
		return "", fmt.Errorf("precio no válido")
	}
	a := modelo.Articulo{Codigo: codigo, Nombre: strings.TrimSpace(r.FormValue("nombre")), PrecioVenta: precio}
	return "Artículo registrado", s.t.RegistrarArticulo(a, r.FormValue("perecedero") != "")
}

// pedido lee las filas del formulario e ignora las vacías.
func (s *servidor) pedido(r *http.Request) (string, error) {
	var lineas []modelo.DetallePedido
	for i, texto := range r.Form["codigo"] {
		if texto == "" {
			continue
		}
		var d modelo.DetallePedido
		var e1, e2, e3, e4, e5 error
		d.CodigoArticulo, e1 = strconv.Atoi(texto)
		d.Cantidad, e2 = strconv.Atoi(r.Form["cantidad"][i])
		d.CostoUnitario, e3 = strconv.ParseFloat(r.Form["costo"][i], 64)
		if lote := r.Form["lote"][i]; lote != "" {
			d.LoteID, e4 = strconv.Atoi(lote)
		}
		if vence := r.Form["vence"][i]; vence != "" {
			d.FechaVencimiento, e5 = time.ParseInLocation("2006-01-02", vence, time.Local)
		}
		if e1 != nil || e2 != nil || e3 != nil || e4 != nil || e5 != nil {
			return "", fmt.Errorf("revise los datos de la fila %d", i+1)
		}
		lineas = append(lineas, d)
	}
	return "Pedido registrado", s.t.RegistrarPedido(lineas)
}

func (s *servidor) venta(r *http.Request) (string, error) {
	var lineas []modelo.DetalleVenta
	for i, texto := range r.Form["codigo"] {
		if texto == "" {
			continue
		}
		codigo, e1 := strconv.Atoi(texto)
		cantidad, e2 := strconv.Atoi(r.Form["cantidad"][i])
		if e1 != nil || e2 != nil {
			return "", fmt.Errorf("revise los datos de la fila %d", i+1)
		}
		lineas = append(lineas, modelo.DetalleVenta{CodigoArticulo: codigo, Cantidad: cantidad})
	}
	v, err := s.t.RegistrarVenta(lineas)
	if err != nil {
		return "", err
	}
	msg := "Venta registrada\n"
	for _, d := range v.Detalles {
		msg += fmt.Sprintf("artículo %d x %d = $%.2f\n", d.CodigoArticulo, d.Cantidad, d.Subtotal)
	}
	return msg + fmt.Sprintf("TOTAL: $%.2f", v.Total), nil
}
