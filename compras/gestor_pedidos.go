package compras

import (
	"fmt"
	"sync"
)

// GestorPedidos almacena y administra todos los pedidos
// generados dentro del sistema.
type GestorPedidos struct {
	mu      sync.RWMutex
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
	g.mu.Lock()
	defer g.mu.Unlock()
	pedido *Pedido,
) {

	g.pedidos[pedido.ID()] = pedido
}

// BuscarPedido recupera un pedido por ID.
func (g *GestorPedidos) BuscarPedido(id int,) (*Pedido, error) {
	g.mu.RLock()
	defer g.mu.RUnlock()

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
	g.mu.RLock()
	defer g.mu.RUnlock()

	lista := make([]*Pedido, 0)

	for _, pedido := range g.pedidos {

		lista = append(
			lista,
			pedido,
		)
	}

	return lista
}
