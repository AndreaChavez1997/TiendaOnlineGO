package compras

import (
	"fmt"
)

// GestorPedidos almacena y administra todos los pedidos
// generados dentro del sistema.
type GestorPedidos struct {
	pedidos map[int]*Pedido
}

// NewGestorPedidos crea una nueva colección de pedidos.
func NewGestorPedidos() *GestorPedidos {

	return &GestorPedidos{
		pedidos: make(map[int]*Pedido),
	}
}

// RegistrarPedido almacena un pedido generado.
func (g *GestorPedidos) RegistrarPedido(
	pedido *Pedido,
) {

	g.pedidos[pedido.ID()] = pedido
}

// BuscarPedido recupera un pedido por ID.
func (g *GestorPedidos) BuscarPedido(
	id int,
) (*Pedido, error) {

	pedido, existe := g.pedidos[id]

	if !existe {

		return nil, fmt.Errorf(
			"pedido %d no encontrado",
			id,
		)
	}

	return pedido, nil
}

// ObtenerTodos devuelve todos los pedidos registrados.
func (g *GestorPedidos) ObtenerTodos() []*Pedido {

	lista := make([]*Pedido, 0)

	for _, pedido := range g.pedidos {

		lista = append(
			lista,
			pedido,
		)
	}

	return lista
}
