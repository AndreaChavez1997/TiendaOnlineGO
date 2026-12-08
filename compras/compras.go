// Package compras gestiona el carrito de compras y la generación de pedidos.
package compras

import (
	"errors"
	"fmt"

	"github.com/AndreaChavez1997/AprendizajeAutonomo1ACH/productos"
	"github.com/AndreaChavez1997/AprendizajeAutonomo1ACH/usuarios"
)

// Carrito mantiene un slice ordenado de los productos elegidos por un cliente.
type Carrito struct {
	cliente *usuarios.Usuario
	items   []*productos.Producto
}

// NewCarrito inicializa un carrito vacío para un cliente válido.
func NewCarrito(cliente *usuarios.Usuario) (*Carrito, error) {
	if cliente == nil {
		return nil, errors.New("el carrito requiere un cliente válido")
	}
	return &Carrito{
		cliente: cliente,
		items:   make([]*productos.Producto, 0),
	}, nil
}

// AgregarAlCarrito descuenta 1 unidad del stock y añade el producto al slice.
func (c *Carrito) AgregarAlCarrito(p *productos.Producto) error {
	if p == nil {
		return errors.New("producto inválido")
	}
	if err := p.DescontarStock(1); err != nil {
		return err
	}
	c.items = append(c.items, p)
	return nil
}

// EliminarDelCarrito remueve un producto del slice por nombre y devuelve su stock al inventario.
func (c *Carrito) EliminarDelCarrito(nombreProducto string) error {
	for i, item := range c.items {
		if item.Nombre() == nombreProducto {
			item.DevolverStock(1)
			c.items = append(c.items[:i], c.items[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("el producto '%s' no está en tu carrito", nombreProducto)
}

// CalcularTotal suma los precios de los artículos en el carrito.
func (c Carrito) CalcularTotal() float64 {
	var total float64
	for _, item := range c.items {
		total += item.Precio()
	}
	return total
}

// MostrarCarrito despliega los productos agregados y el total acumulado.
func (c Carrito) MostrarCarrito() {
	fmt.Printf("--- Carrito de %s ---\n", c.cliente.Nombre())
	if len(c.items) == 0 {
		fmt.Println("  (El carrito está vacío)")
		return
	}
	for i, item := range c.items {
		fmt.Printf("  %d. %s - $%.2f\n", i+1, item.Nombre(), item.Precio())
	}
	fmt.Printf("  Subtotal: $%.2f\n", c.CalcularTotal())
}

// Pedido representa una orden de compra generada desde un carrito.
type Pedido struct {
	id      int
	cliente *usuarios.Usuario
	total   float64
	estado  string
}

// GenerarPedido crea una orden confirmada y vacía el carrito actual.
func (c *Carrito) GenerarPedido(idPedido int) (*Pedido, error) {
	if len(c.items) == 0 {
		return nil, errors.New("no puedes generar un pedido con el carrito vacío")
	}
	pedido := &Pedido{
		id:      idPedido,
		cliente: c.cliente,
		total:   c.CalcularTotal(),
		estado:  "Pendiente de Pago",
	}
	c.items = make([]*productos.Producto, 0)
	return pedido, nil
}

// Getters de Pedido
func (p Pedido) ID() int                    { return p.id }
func (p Pedido) Cliente() *usuarios.Usuario { return p.cliente }
func (p Pedido) Total() float64             { return p.total }
func (p Pedido) Estado() string             { return p.estado }

// SetEstado actualiza el estado del pedido con validación.
func (p *Pedido) SetEstado(nuevoEstado string) error {
	if nuevoEstado == "" {
		return errors.New("el estado no puede estar vacío")
	}
	p.estado = nuevoEstado
	return nil
}
// NewPedido crea una nueva instancia de Pedido aplicando las mismas
// validaciones utilizadas en la generación desde el carrito.
//
// Este constructor será utilizado por los servicios web de la API
// para registrar pedidos sin acceder directamente a campos privados.
func NewPedido(
	id int,
	cliente *usuarios.Usuario,
	total float64,
) (*Pedido, error) {

	if cliente == nil {
		return nil, errors.New(
			"el pedido requiere un cliente válido",
		)
	}

	if total <= 0 {
		return nil, errors.New(
			"el total debe ser mayor a cero",
		)
	}

	return &Pedido{
		id:       id,
		cliente:  cliente,
		total:    total,
		estado:   "Pendiente de Pago",
	}, nil
}