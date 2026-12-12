package logica

import "tienda/modelo"

// borrador guarda copias: si una línea falla, el inventario no cambia.
type borrador map[int]modelo.Inventariable

func (t *Tienda) copia(b borrador, codigo int) (modelo.Inventariable, error) {
	if a, ok := b[codigo]; ok {
		return a, nil
	}
	original, err := t.Buscar(codigo)
	if err != nil {
		return nil, err
	}
	switch v := original.(type) {
	case *modelo.Durable:
		c := *v
		b[codigo] = &c
	case *modelo.Perecedero:
		c := *v
		c.Lotes = append([]modelo.Lote(nil), v.Lotes...)
		b[codigo] = &c
	}
	return b[codigo], nil
}

// confirmar pasa las copias al inventario real.
func (t *Tienda) confirmar(b borrador) {
	for codigo, a := range b {
		switch v := a.(type) {
		case *modelo.Durable:
			*t.Durables[codigo] = *v
		case *modelo.Perecedero:
			*t.Perecederos[codigo] = *v
		}
	}
}
