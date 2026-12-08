package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/AndreaChavez1997/AprendizajeAutonomo1ACH/compras"
	"github.com/AndreaChavez1997/AprendizajeAutonomo1ACH/pagos"
	"github.com/AndreaChavez1997/AprendizajeAutonomo1ACH/productos"
	"github.com/AndreaChavez1997/AprendizajeAutonomo1ACH/usuarios"
)

// leerTexto lee una línea completa desde la consola (permite los espacios en nombres de productos).
func leerTexto(scanner *bufio.Scanner, mensaje string) string {
	fmt.Print(mensaje)
	scanner.Scan()
	return strings.TrimSpace(scanner.Text())
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	// Inicialización de gestores principales
	gestorUsuarios := usuarios.NewGestorUsuarios()
	inventario := productos.NewInventario()
	gestorPagos := pagos.NewGestorPagos()
	gestorPedidos := compras.NewGestorPedidos()

	// Mapa para conservar el carrito individual de cada cliente entre sesiones
	carritosPorCliente := make(map[string]*compras.Carrito)
	// Mapa para almacenar los pedidos generados por ID
	pedidos := make(map[int]*compras.Pedido)
	siguienteIDPedido := 1001

	// Datos iniciales precargados para pruebas 
	andrea, err := usuarios.NewUsuario("Andrea", "andrea@tiendaandy.com", "Administrador")
	if err != nil {
		log.Fatal(err)
	}
	valery, err := usuarios.NewUsuario("Valery", "valery@correo.com", "Cliente")
	if err != nil {
		log.Fatal(err)
	}
	if err := gestorUsuarios.Registrar(andrea); err != nil {
		log.Fatal(err)
	}
	if err := gestorUsuarios.Registrar(valery); err != nil {
		log.Fatal(err)
	}

	p1, _ := productos.NewProducto("Blusa Formal", "Blusas", 35.50, 10)
	p2, _ := productos.NewProducto("Mom Jean", "Pantalones", 39.80, 5)
	p3, _ := productos.NewProducto("Zapatos Casuales", "Zapatos", 55.00, 4)
	_ = inventario.RegistrarProducto(p1)
	_ = inventario.RegistrarProducto(p2)
	_ = inventario.RegistrarProducto(p3)
	// =================================
// PEDIDO DE PRUEBA
// =================================
//
// Se registra un pedido inicial para poder
// probar los endpoints GET /pedidos y
// GET /pedido?id=1001.

	pedidoPruebaCliente, _ := usuarios.NewUsuario(
	"ClientePrueba",
	"cliente@correo.com",
	"Cliente",
)

pedidoPrueba := &compras.Pedido{}

	// Menú principal de inicio de sesión
	for {
		fmt.Println("\n==========================================")
		fmt.Println("   SISTEMA E-COMMERCE: TIENDA ONLINE ANDY ")
		fmt.Println("==========================================")
		fmt.Println("Usuarios: (Administrador) | (Cliente)")
		nombreUsuario := leerTexto(scanner, "Ingresa tu nombre de usuario (o escribe 'salir'): ")

		if strings.EqualFold(nombreUsuario, "salir") {
			fmt.Println("¡Gracias por usar Tienda Online Andy!")
			break
		}

		usuarioActual, err := gestorUsuarios.BuscarPorNombre(nombreUsuario)
		if err != nil {
			fmt.Println("Error:", err)
			continue
		}

		usuarioActual.IniciarSesion()
		fmt.Printf("\nBienvenido/a %s | Rol: %s\n", usuarioActual.Nombre(), usuarioActual.Rol())

		// Permisos según el rol
		if usuarioActual.Rol() == "Administrador" {
			menuAdministrador(scanner, gestorUsuarios, inventario)
		} else {
			// Obtener o crear el carrito personal del cliente
			carrito, existe := carritosPorCliente[usuarioActual.Nombre()]
			if !existe {
				carrito, err = compras.NewCarrito(usuarioActual)
				if err != nil {
					fmt.Println("Error creando carrito:", err)
					continue
				}
				carritosPorCliente[usuarioActual.Nombre()] = carrito
			}
			menuCliente(scanner, usuarioActual, inventario, carrito, pedidos, &siguienteIDPedido, gestorPagos)
		}

		usuarioActual.CerrarSesion()
	}
}

// menuAdministrador restringe las operaciones exclusivamente a gestión de usuarios e inventario.
func menuAdministrador(scanner *bufio.Scanner, gestorUsuarios *usuarios.GestorUsuarios, inventario *productos.Inventario) {
	for {
		fmt.Println("\n--- MENÚ ADMINISTRADOR ---")
		fmt.Println("1. Registrar nuevo usuario")
		fmt.Println("2. Consultar usuarios")
		fmt.Println("3. Registrar nuevo producto en inventario")
		fmt.Println("4. Consultar productos")
		fmt.Println("5. Actualizar producto")
		fmt.Println("6. Eliminar producto")
		fmt.Println("0. Cerrar sesión")

		opcion := leerTexto(scanner, "Selecciona una opción: ")

		switch opcion {
		case "1":
			nombre := leerTexto(scanner, "Nombre del nuevo usuario: ")
			email := leerTexto(scanner, "Correo electrónico: ")
			rol := leerTexto(scanner, "Rol ('Administrador' o 'Cliente'): ")
			nuevoUsuario, err := usuarios.NewUsuario(nombre, email, rol)
			if err != nil {
				fmt.Println("Error de validación:", err)
				continue
			}
			if err := gestorUsuarios.Registrar(nuevoUsuario); err != nil {
				fmt.Println("Error al registrar:", err)
			} else {
				fmt.Println("Usuario registrado exitosamente.")
			}

		case "2":
			gestorUsuarios.ConsultarUsuarios()

		case "3":
			nombre := leerTexto(scanner, "Nombre del producto: ")
			categoria := leerTexto(scanner, "Categoría (Blusas, Pantalones, Zapatos): ")
			precioStr := leerTexto(scanner, "Precio ($): ")
			stockStr := leerTexto(scanner, "Stock inicial: ")

			precio, errPrecio := strconv.ParseFloat(precioStr, 64)
			stock, errStock := strconv.Atoi(stockStr)
			if errPrecio != nil || errStock != nil {
				fmt.Println("Error: precio y stock deben ser valores numéricos válidos.")
				continue
			}

			prod, err := productos.NewProducto(nombre, categoria, precio, stock)
			if err != nil {
				fmt.Println("Error de validación:", err)
				continue
			}
			if err := inventario.RegistrarProducto(prod); err != nil {
				fmt.Println("Error al registrar producto:", err)
			} else {
				fmt.Println("Producto agregado al inventario.")
			}

		case "4":
			inventario.ConsultarProductos()

		case "5":
			nombre := leerTexto(scanner, "Nombre del producto a actualizar: ")
			precioStr := leerTexto(scanner, "Nuevo precio ($): ")
			stockStr := leerTexto(scanner, "Nuevo stock: ")

			precio, errPrecio := strconv.ParseFloat(precioStr, 64)
			stock, errStock := strconv.Atoi(stockStr)
			if errPrecio != nil || errStock != nil {
				fmt.Println("Error: ingresa números válidos.")
				continue
			}

			if err := inventario.ActualizarProducto(nombre, precio, stock); err != nil {
				fmt.Println("Error al actualizar:", err)
			} else {
				fmt.Println("Producto actualizado correctamente.")
			}

		case "6":
			nombre := leerTexto(scanner, "Nombre del producto a eliminar: ")
			if err := inventario.EliminarProducto(nombre); err != nil {
				fmt.Println("Error al eliminar:", err)
			} else {
				fmt.Println("Producto eliminado del inventario.")
			}

		case "0":
			fmt.Println("Cerrando sesión de Administrador...")
			return

		default:
			fmt.Println("Opción no válida.")
		}
	}
}

// menuCliente limita las operaciones exclusivamente al flujo de compra, pagos y consulta de envíos.
func menuCliente(
	scanner *bufio.Scanner,
	cliente *usuarios.Usuario,
	inventario *productos.Inventario,
	carrito *compras.Carrito,
	pedidos map[int]*compras.Pedido,
	siguienteID *int,
	gestorPagos *pagos.GestorPagos,
) {
	for {
		fmt.Println("\n--- MENÚ CLIENTE ---")
		fmt.Println("1. Ver catálogo de productos")
		fmt.Println("2. Agregar producto al carrito")
		fmt.Println("3. Eliminar producto del carrito")
		fmt.Println("4. Ver carrito")
		fmt.Println("5. Generar pedido")
		fmt.Println("6. Registrar pago (con notificación al correo)")
		fmt.Println("7. Consultar envío")
		fmt.Println("0. Cerrar sesión")

		opcion := leerTexto(scanner, "Selecciona una opción: ")

		switch opcion {
		case "1":
			inventario.ConsultarProductos()

		case "2":
			nombre := leerTexto(scanner, "Nombre exacto del producto a agregar: ")
			prod, err := inventario.ObtenerProducto(nombre)
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}
			if err := carrito.AgregarAlCarrito(prod); err != nil {
				fmt.Println("No se pudo agregar:", err)
			} else {
				fmt.Printf("'%s' agregado a tu carrito.\n", prod.Nombre())
			}

		case "3":
			nombre := leerTexto(scanner, "Nombre del producto a quitar del carrito: ")
			if err := carrito.EliminarDelCarrito(nombre); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Printf("'%s' eliminado del carrito y stock devuelto.\n", nombre)
			}

		case "4":
			carrito.MostrarCarrito()

		case "5":
			pedido, err := carrito.GenerarPedido(*siguienteID)
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}
			pedidos[pedido.ID()] = pedido
			fmt.Printf("¡Pedido #%d generado exitosamente! Total a pagar: $%.2f | Estado: %s\n",
				pedido.ID(), pedido.Total(), pedido.Estado())
			*siguienteID++

		case "6":
			idStr := leerTexto(scanner, "Ingresa el ID del pedido a pagar (ej. 1001): ")
			idPedido, err := strconv.Atoi(idStr)
			if err != nil {
				fmt.Println("ID de pedido inválido.")
				continue
			}
			pedido, existe := pedidos[idPedido]
			if !existe || pedido.Cliente().Nombre() != cliente.Nombre() {
				fmt.Println("No se encontró un pedido tuyo con ese ID.")
				continue
			}
			if pedido.Estado() == "Pagado" {
				fmt.Println("Este pedido ya fue pagado anteriormente.")
				continue
			}

			fmt.Println("Selecciona método de pago: [1] Tarjeta | [2] Transferencia Bancaria")
			tipoPago := leerTexto(scanner, "Opción: ")

			var metodo pagos.MetodoPago
			if tipoPago == "1" {
				num := leerTexto(scanner, "Número de tarjeta: ")
				metodo, err = pagos.NewPagoTarjeta(num, cliente.Nombre())
			} else if tipoPago == "2" {
				banco := leerTexto(scanner, "Nombre del banco: ")
				ref := leerTexto(scanner, "Número de comprobante/referencia: ")
				metodo, err = pagos.NewPagoTransferencia(banco, ref)
			} else {
				fmt.Println("Método de pago no válido.")
				continue
			}

			if err != nil {
				fmt.Println("Error en datos de pago:", err)
				continue
			}

			// Llamada polimórfica: cobra y envía notificación al correo del cliente
			if err := gestorPagos.RegistrarPago(pedido.ID(), cliente.Nombre(), cliente.Email(), pedido.Total(), metodo); err != nil {
				fmt.Println("Error procesando el pago:", err)
			} else {
				_ = pedido.SetEstado("Pagado")
				fmt.Printf("Estado del pedido #%d actualizado a: %s\n", pedido.ID(), pedido.Estado())
			}

		case "7":
			idStr := leerTexto(scanner, "Ingresa el ID del pedido para consultar su envío: ")
			idPedido, err := strconv.Atoi(idStr)
			if err != nil {
				fmt.Println("ID inválido.")
				continue
						}
			if err := gestorPagos.ConsultarEnvio(idPedido); err != nil {
				fmt.Println("Aviso:", err)
						}
		case "0":
			fmt.Println("Cerrando sesión de Cliente...")
			return
			default:
			fmt.Println("Opción no válida.")
					}
			}
}