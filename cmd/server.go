package main

import (
	"log"
	"net/http"

	"github.com/AndreaChavez1997/AprendizajeAutonomo1ACH/compras"
	"github.com/AndreaChavez1997/AprendizajeAutonomo1ACH/handlers"
	"github.com/AndreaChavez1997/AprendizajeAutonomo1ACH/productos"
	"github.com/AndreaChavez1997/AprendizajeAutonomo1ACH/usuarios"
)

func main() {

	// =================================
	// GESTORES DEL SISTEMA
	// =================================

	gestorUsuarios := usuarios.NewGestorUsuarios()
	inventario := productos.NewInventario()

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
// Se registra un pedido inicial para poder
// probar los endpoints GET /pedidos y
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

	log.Println("Servidor iniciado en puerto 8080")
	log.Println("GET    /usuarios")
	log.Println("POST   /usuarios")
	log.Println("GET    /productos")
	log.Println("POST   /productos")
	log.Println("PUT    /productos")
	log.Println("DELETE /productos")

	// =================================
	// MENSAJES DE INICIO DEL SERVIDOR
	// =================================
	//
	// Estos mensajes muestran los servicios
	// REST actualmente disponibles.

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

	// =================================
	// INICIO DEL SERVIDOR HTTP
	// =================================

	log.Fatal(
		http.ListenAndServe(
			":8080",
			nil,
		),
	)
}

}
