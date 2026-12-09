package main

import (
	"log"
	"net/http"

	"github.com/AndreaChavez1997/AprendizajeAutonomo1ACH/compras"
	"github.com/AndreaChavez1997/AprendizajeAutonomo1ACH/handlers"
	"github.com/AndreaChavez1997/AprendizajeAutonomo1ACH/productos"
	"github.com/AndreaChavez1997/AprendizajeAutonomo1ACH/usuarios"
	"github.com/AndreaChavez1997/AprendizajeAutonomo1ACH/pagos"
)

func main() {

	// =================================
	// GESTORES DEL SISTEMA
	// =================================
	//
	// Cada gestor almacena y administra
	// una entidad principal del sistema.

	gestorUsuarios := usuarios.NewGestorUsuarios()
	inventario := productos.NewInventario()
	gestorPedidos := compras.NewGestorPedidos()
	gestorPagos := pagos.NewGestorPagos()

	// =================================
	// USUARIOS DE PRUEBA
	// =================================

	andrea, _ := usuarios.NewUsuario(
		"Andrea",
		"andrea@tiendaandy.com",
		"Administrador",
	)

	valery, _ := usuarios.NewUsuario(
		"Valery",
		"valery@correo.com",
		"Cliente",
	)

	_ = gestorUsuarios.Registrar(andrea)
	_ = gestorUsuarios.Registrar(valery)

	// =================================
	// PRODUCTOS DE PRUEBA
	// =================================

	p1, _ := productos.NewProducto(
		"Blusa Formal",
		"Blusas",
		35.50,
		10,
	)

	p2, _ := productos.NewProducto(
		"Mom Jean",
		"Pantalones",
		39.80,
		5,
	)

	_ = inventario.RegistrarProducto(p1)
	_ = inventario.RegistrarProducto(p2)

	// =================================
	// PEDIDO DE PRUEBA
	// =================================
	//
	// Este pedido permite probar los
	// servicios GET /pedidos y
	// GET /pedido?id=1001.

	clientePedido, _ := usuarios.NewUsuario(
		"ClientePedido",
		"pedido@correo.com",
		"Cliente",
	)

	pedidoPrueba, _ := compras.NewPedido(
		1001,
		clientePedido,
		75.50,
	)

	gestorPedidos.RegistrarPedido(
		pedidoPrueba,
	)

	// =================================
	// HANDLERS
	// =================================

	usuarioHandler := handlers.NewUsuarioHandler(
		gestorUsuarios,
	)

	productoHandler := handlers.NewProductoHandler(
		inventario,
	)

	pedidoHandler := handlers.NewPedidoHandler(
		gestorPedidos,
	)

	pagoHandler := handlers.NewPagoHandler(
	gestorPagos,
	)
	// =================================
	// RUTA PRINCIPAL
	// =================================

	http.HandleFunc("/", func(
		w http.ResponseWriter,
		r *http.Request,
	) {

		w.Write(
			[]byte("API Tienda Online Andy"),
		)
	})

	// =================================
	// USUARIOS
	// GET /usuarios
	// POST /usuarios
	// =================================

	http.HandleFunc(
		"/usuarios",
		func(
			w http.ResponseWriter,
			r *http.Request,
		) {

			switch r.Method {

			case http.MethodGet:

				usuarioHandler.GetUsuarios(
					w,
					r,
				)

			case http.MethodPost:

				usuarioHandler.CrearUsuario(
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
	// PRODUCTOS
	// GET /productos
	// POST /productos
	// PUT /productos
	// DELETE /productos
	// =================================

	http.HandleFunc(
		"/productos",
		func(
			w http.ResponseWriter,
			r *http.Request,
		) {

			switch r.Method {

			case http.MethodGet:

				productoHandler.GetProductos(
					w,
					r,
				)

			case http.MethodPost:

				productoHandler.CrearProducto(
					w,
					r,
				)

			case http.MethodPut:

				productoHandler.ActualizarProducto(
					w,
					r,
				)

			case http.MethodDelete:

				productoHandler.EliminarProducto(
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
	// PEDIDO
	// GET  /pedido?id=1001
	// POST /pedido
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

// =================================
// PAGOS
// POST /pago
// =================================

http.HandleFunc(
	"/pago",
	func(
		w http.ResponseWriter,
		r *http.Request,
	) {

		switch r.Method {

		case http.MethodPost:

			pagoHandler.RegistrarPago(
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
// ENVIOS
// GET /envio?id=1001
// =================================

http.HandleFunc(
	"/envio",
	func(
		w http.ResponseWriter,
		r *http.Request,
	) {

		switch r.Method {

		case http.MethodGet:

			pagoHandler.ConsultarEnvio(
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
	// INFORMACIÓN DE INICIO
	// =================================

	log.Println("Servidor iniciado en puerto 8080")

	log.Println("GET    /usuarios")
	log.Println("POST   /usuarios")

	log.Println("GET    /productos")
	log.Println("POST   /productos")
	log.Println("PUT    /productos")
	log.Println("DELETE /productos")

	log.Println("GET    /pedidos")
	log.Println("GET    /pedido?id=1001")
	log.Println("POST   /pedido")

	log.Println("GET    /pedido?id=1001")
	log.Println("POST   /pedido")

	log.Println("POST   /pago")
	log.Println("GET    /envio?id=1001")

	// =================================
	// INICIO DEL SERVIDOR
	// =================================

	log.Fatal(
		http.ListenAndServe(
			":8080",
			nil,
		),
	)
}
