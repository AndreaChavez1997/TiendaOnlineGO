// Package productos administra el catálogo de prendas y el control de inventario de la tienda.
package productos

import (
	"errors"
	"fmt"
	"strings"
)

// Producto modela una prenda de vestir con atributos encapsulados.
type Producto struct {
	nombre    string
	categoria string
	precio    float64
	stock     int
}

// NewProducto valida los datos antes de instanciar un Producto.
func NewProducto(nombre, categoria string, precio float64, stock int) (*Producto, error) {
	if strings.TrimSpace(nombre) == "" || strings.TrimSpace(categoria) == "" {
		return nil, errors.New("nombre y categoría son obligatorios")
	}
	if precio <= 0 {
		return nil, errors.New("el precio debe ser mayor a 0")
	}
	if stock < 0 {
		return nil, errors.New("el stock no puede ser negativo")
	}
	return &Producto{
		nombre:    nombre,
		categoria: categoria,
		precio:    precio,
		stock:     stock,
	}, nil
}

// Getters
func (p Producto) Nombre() string    { return p.nombre }
func (p Producto) Categoria() string { return p.categoria }
func (p Producto) Precio() float64   { return p.precio }
func (p Producto) Stock() int        { return p.stock }

// SetPrecio modifica el precio con validación (receptor puntero).
func (p *Producto) SetPrecio(nuevoPrecio float64) error {
	if nuevoPrecio <= 0 {
		return errors.New("el nuevo precio debe ser mayor a cero")
	}
	p.precio = nuevoPrecio
	return nil
}

// SetStock modifica el stock disponible con validación (receptor puntero).
func (p *Producto) SetStock(nuevoStock int) error {
	if nuevoStock < 0 {
		return errors.New("el stock no puede ser negativo")
	}
	p.stock = nuevoStock
	return nil
}

// DescontarStock reduce el inventario cuando se agrega un artículo al carrito.
func (p *Producto) DescontarStock(cantidad int) error {
	if cantidad <= 0 {
		return errors.New("cantidad inválida")
	}
	if p.stock < cantidad {
		return fmt.Errorf("stock insuficiente para '%s' (disponible: %d)", p.nombre, p.stock)
	}
	p.stock -= cantidad
	return nil
}

// DevolverStock reintegra unidades al inventario si se quita el producto del carrito.
func (p *Producto) DevolverStock(cantidad int) {
	if cantidad > 0 {
		p.stock += cantidad
	}
}

// Inventario almacena los productos en un map indexado por nombre para acceso directo.
type Inventario struct {
	catalogo map[string]*Producto
}

// NewInventario crea un inventario vacío.
func NewInventario() *Inventario {
	return &Inventario{
		catalogo: make(map[string]*Producto),
	}
}

// RegistrarProducto añade una nueva prenda verificando que no esté duplicada.
func (inv *Inventario) RegistrarProducto(p *Producto) error {
	if p == nil {
		return errors.New("producto inválido")
	}
	if _, existe := inv.catalogo[p.Nombre()]; existe {
		return fmt.Errorf("el producto '%s' ya existe en el inventario", p.Nombre())
	}
	inv.catalogo[p.Nombre()] = p
	return nil
}

// ObtenerProducto busca una prenda por su clave en el mapa.
func (inv Inventario) ObtenerProducto(nombre string) (*Producto, error) {
	p, existe := inv.catalogo[nombre]
	if !existe {
		return nil, fmt.Errorf("el producto '%s' no existe en el catálogo", nombre)
	}
	return p, nil
}

// ActualizarProducto actualiza precio y stock de un producto existente mediante sus setters.
func (inv *Inventario) ActualizarProducto(nombre string, nuevoPrecio float64, nuevoStock int) error {
	p, err := inv.ObtenerProducto(nombre)
	if err != nil {
		return err
	}
	if err := p.SetPrecio(nuevoPrecio); err != nil {
		return err
	}
	if err := p.SetStock(nuevoStock); err != nil {
		return err
	}
	return nil
}

// EliminarProducto remueve una prenda del mapa usando delete.
func (inv *Inventario) EliminarProducto(nombre string) error {
	if _, existe := inv.catalogo[nombre]; !existe {
		return fmt.Errorf("no se puede eliminar: '%s' no existe", nombre)
	}
	delete(inv.catalogo, nombre)
	return nil
}

// ConsultarProductos imprime todas las prendas registradas.
func (inv Inventario) ConsultarProductos() {
	fmt.Println("--- Catálogo de Productos ---")
	if len(inv.catalogo) == 0 {
		fmt.Println("  (No hay productos registrados)")
		return
	}
	for _, p := range inv.catalogo {
		fmt.Printf("  • %s [%s] | Precio: $%.2f | Stock: %d\n", p.Nombre(), p.Categoria(), p.Precio(), p.Stock())
	}
}

// ObtenerTodos devuelve una colección de todos los productos
// registrados dentro del inventario.
//
// Se utiliza principalmente por los servicios web para generar
// respuestas JSON.
func (inv *Inventario) ObtenerTodos() []*Producto {

	lista := make([]*Producto, 0)

	for _, producto := range inv.catalogo {
		lista = append(lista, producto)
	}

	return lista
}

// =================================
// PEDIDOS
// GET /pedidos
// =================================

http.HandleFunc(
	"/pedidos",
	func(
		w http.ResponseWriter,
		r *http.Request,
	) {

		switch r.Method {

		case http.MethodGet:

			pedidoHandler.GetPedidos(
				w,
				r,
			)

		default:

			http.Error(
				w,
				"Metodo no permitido",
				http.StatusMethodNotAllowed,
			)
		}
	},
)

// =================================
// PEDIDO POR ID
// GET /pedido?id=1001
// =================================

http.HandleFunc(
	"/pedido",
	func(
		w http.ResponseWriter,
		r *http.Request,
	) {

		switch r.Method {

		case http.MethodGet:

			pedidoHandler.GetPedidoPorID(
				w,
				r,
			)

		case http.MethodPost:

			pedidoHandler.CrearPedido(
				w,
				r,
			)

		default:

			http.Error(
				w,
				"Metodo no permitido",
				http.StatusMethodNotAllowed,
			)
		}
	},
)

