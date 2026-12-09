# Sistema de Gestión de E-commerce GO - Tienda Online Andy

## Objetivo

Desarrollar un Sistema de Gestión de E-commerce para una tienda de ropa utilizando programación estructurada, programación orientada a objetos, concurrencia y servicios web en el lenguaje Go, permitiendo administrar usuarios, productos, compras, pagos y envíos mediante control de acceso por roles (**Administrador** y **Cliente**) para optimizar los procesos de venta en línea.

La aplicación evolucionó desde una solución basada en consola hacia una API REST capaz de exponer funcionalidades mediante HTTP y JSON, reutilizando toda la lógica de negocio desarrollada durante los aprendizajes autónomos anteriores.

---

# Arquitectura del Proyecto

El sistema se organiza en paquetes independientes según su responsabilidad:

```text
AprendizajeAutonomo1ACH
│
├── cmd
│   └── server.go
│
├── handlers
│   ├── usuarios_handler.go
│   ├── productos_handler.go
│   ├── pedidos_handler.go
│   └── pagos_handler.go
│
├── usuarios
│   ├── usuarios.go
│   └── dto.go
│
├── productos
│   ├── productos.go
│   └── dto.go
│
├── compras
│   ├── compras.go
│   ├── dto.go
│   └── gestor_pedidos.go
│
├── pagos
│   ├── pagos.go
│   └── dto.go
│
├── tests
│   ├── usuarios_test.go
│   ├── productos_test.go
│   ├── pedidos_test.go
│   └── usuarios_handler_test.go
│
├── main.go
└── README.md
```

## Descripción de Paquetes

### `main.go`

Versión original del sistema desarrollada durante los Aprendizajes Autónomos 1 y 2. Implementa el acceso al sistema mediante consola y control de acceso por roles.

### `cmd/server.go`

Punto de entrada de la API REST. Configura el servidor HTTP, registra los endpoints y conecta los servicios web con la lógica de negocio del sistema.

### `handlers`

Implementa la capa web de la aplicación.

Archivos:

```text
usuarios_handler.go
productos_handler.go
pedidos_handler.go
pagos_handler.go
```

Cada handler recibe solicitudes HTTP, procesa datos JSON y devuelve respuestas serializadas.

### `usuarios`

Gestiona el ciclo de vida de los usuarios.

Responsabilidades:

- Registro de usuarios.
- Autenticación.
- Gestión de roles.
- Inicio y cierre de sesión.
- Validación de información.

### `productos`

Gestiona el catálogo e inventario de productos.

Responsabilidades:

- Registro de productos.
- Actualización de precios.
- Gestión de stock.
- Eliminación de productos.
- Consulta de inventario.

### `compras`

Gestiona el proceso de compra.

Responsabilidades:

- Carrito de compras.
- Generación de pedidos.
- Cálculo de totales.
- Administración de pedidos.

### `pagos`

Gestiona el procesamiento de pagos y seguimiento de envíos.

Responsabilidades:

- Registro de transacciones.
- Procesamiento de pagos.
- Notificaciones por correo.
- Estados de envío.

### `tests`

Contiene pruebas unitarias e integración para validar la lógica de negocio y los servicios web.

---

# Diagrama de Flujo del Sistema

```mermaid
flowchart TD
 Inicio([Inicio: main.go]) --> Init[Inicializar Gestores, Inventario y Datos Base]
 Init --> Login[/Ingresar nombre de usuario o 'salir'/]
 Login --> Salir{¿Es 'salir'?}
 Salir -- Sí --> Fin([Fin del programa])
 Salir -- No --> Buscar{¿Usuario existe en map?}
 Buscar -- No --> ErrorUser[Mostrar error] --> Login
 Buscar -- Sí --> Sesion[IniciarSesion: activo = true]
 Sesion --> Rol{¿Rol del Usuario?}

 Rol -- Administrador --> MenuAdmin[/Menú Administrador/]
 MenuAdmin --> OpAdmin{Opción}

 OpAdmin -- Registrar Usuario --> RegUser[NewUsuario + Registrar]
 OpAdmin -- Consultar Usuarios --> ListUser[ConsultarUsuarios]
 OpAdmin -- Registrar Producto --> RegProd[NewProducto + Registrar]
 OpAdmin -- Consultar Productos --> ListProd[ConsultarProductos]
 OpAdmin -- Actualizar Producto --> ActProd[SetPrecio / SetStock]
 OpAdmin -- Eliminar Producto --> DelProd[Delete]

 Rol -- Cliente --> MenuCli[/Menú Cliente/]
 MenuCli --> OpCli{Opción}

 OpCli -- Ver Catálogo --> VerCat[ConsultarProductos]
 OpCli -- Agregar al Carrito --> AddCart[DescontarStock]
 OpCli -- Eliminar del Carrito --> DelCart[DevolverStock]
 OpCli -- Ver Carrito --> VerCar[CalcularTotal]
 OpCli -- Generar Pedido --> GenPed[GenerarPedido]

 GenPed --> Pago{Método de Pago}

 Pago --> Tarj[PagoTarjeta]
 Pago --> Transf[PagoTransferencia]

 Tarj --> MetodoPago
 Transf --> MetodoPago

 MetodoPago --> RegistrarPago
 RegistrarPago --> Envio[ConsultarEnvio]
```

---

# Decisiones de Diseño

## Elección de Entidades (Structs)

Se modelaron entidades cohesivas para separar la información y las responsabilidades del sistema:

### Usuarios

```go
Usuario
GestorUsuarios
```

Permiten la administración centralizada de usuarios, roles y sesiones.

### Productos

```go
Producto
Inventario
```

Permiten encapsular la lógica de inventario y catálogo.

### Compras

```go
Carrito
Pedido
GestorPedidos
```

Separan la selección temporal de productos del pedido confirmado.

### Pagos

```go
GestorPagos
Transaccion
```

Permiten registrar pagos y realizar seguimiento de envíos.

---

## Elección de Estructuras de Datos

### Uso de Maps

```go
map[string]*Usuario
map[string]*Producto
map[int]*Pedido
```

Se eligieron debido a que permiten:

- Acceso en tiempo O(1).
- Búsquedas rápidas.
- Evitar duplicados.
- Actualizaciones eficientes.

### Uso de Slices

```go
[]*Producto
[]*Transaccion
```

Se eligieron porque:

- Mantienen el orden cronológico.
- Crecen dinámicamente.
- Permiten recorridos secuenciales.


## Receptores de Valor y Puntero

### Receptores de Puntero

Utilizados cuando el objeto modifica su estado interno:

```go
SetPrecio()
SetStock()
SetEstado()
RegistraPago()
AgregarAlCarrito()
```

### Receptores de Valor

Utilizados cuando únicamente se consulta informació*:

```go
Nombre()
Precio()
Stock()*Total()
Estado()
```

---

# Aplicación de Contenidos por Semana

# SEMANA 1: Fundamentos de Go

## Sintaxis

Se aplicó el tipado estático de Go mediante tipos:

```go
string
int
float64
bool
```

Se utilizó la inferencia de tipos mediante:

```go
variables:= valor
```

---

## Condicionales

Se implementaron estructuras:

```go
if
else
switch
```

para:

- V*lidación de roles.
- Control de acceso.
- Selección de métodos de pago.
- Menús del sistema.

---

## Estructuras Iterativas

Se utilizaron:

```go
for
for range
```

para recorrer:

- Usuarios.
- Productos.
- Pedidos.
- Transacciones.
- Carritos

---

# SEMANA 2: Manejo de Funciones y Paquetes

## Funciones

El sistema se dividió en funciones y métodos especializados.

Ejemplos:

```go
NewUsuario()
NewProducto()
NewCarrito()
NewPedido()
```

---

## Paquetes

Se implementó modularización mediante:

```text
usuarios
productos
compras
pagos
handlers
```

permitiendo separar responsabilidades y facilitar el mantenimiento.


# SEMANA 3: Estructuras de Datos

## Arrays

Se analizaron arreglos para colecciones de tamaño fijo.

---

## Slices

Implementados en:

```go
Carrito.items
GestorPagos*transacciones
```

permitiendo almacenamiento dinámico.

---

## Maps
Implementados en:

```go
map[string]*Usuario
map[string]*Producto
map[int]*Pedido
```

facilitando búsquedas eficientes.

---

# SEMANA 4: Objetos en Go
## Structs

Se definieron:

```go
Usuario
Producto
Carrito
Pedido
Transaccion
```

como representación de las entidades del negocio.

---

## Métodos

Se asociaron comportamientos específicos mediante métodos.

Ejemplos:

```go
AgregarAlCarrito()
EliminarDelCarrito()
GenerarPedido()
RegistrarPago()
```

---

## Constructores

Se implementaron:

```go
NewUsuario()
NewProducto()
NewCarrito()
NewPedido()
NewPagoTarjeta()
NewPagoTransferencia()
```

para validar los datos antes de la creación de objetos.

---

# SEMANA 5: Encapsulación y Manejo de Errores

## Encapsulación

Los atributos permanecen privados:

```go
nombre string
email string
precio float64
stock int
```

El acceso se realiza mediante getters y setters.

---

## Setters

Se implementaron métodos:

```go
SetPrecio()
SetStock()
SetEmail()
SetEstado()
```

con validaciones de negocio.

---

## Manejo de Errores

Las operaciones críticas retornan:

```go
error
```

para controlar:

- Productos inexistentes.
- Usuarios inexistentes.
- Stock insuficiente.
- Métodos de pago inválidos.
- Carritos vacíos.

---

# SEMANA 6: Interfaces y Polimorfismo

## Interfas MetodoPago

```go
type MetodoPago*interface {
	ProcesarPago(monto float64) error
	EnviarNotificacionCorreo(email string, monto float64) error
	NombreMetodo() string
}
```

---

## Implementaciones

```go
PagoTarjeta
PagoTransferencia
```

---
## Polimorfismo

El gestor recibe cualquier implementación válida:

```go
RegistrarPago(
	idPedido,
	cliente,
	email,
	monto,
	metodo MetodoPago,
)
```

permitiendo agregar nuevos métodos de pago sin modificar la lógica existente.

---

# SEMANA 7: CONCURRENCIA Y SERVICIOS WEB


## Introducción a la Concurrencia

Al transformar el sistema en una API REST fue necesario proteger recursos compartidos ante múltiples solicitudes simultáneas.

Se implementó:

```go
sync.RWMutex
```

en:

```go
GestorUsuarios
Inventario
GestorPedidos*GestorPagos
```

garantizando inteoridad de datos y evitando condiciones de carrera.

---

## Goroutines

Cada solicitud HTTP es proces*da mediante goroutines proporcionalas automáticamente por:

```go
net/http
```

permitiendo múltiples operaciones simultáneas.

Ejemplos:

```http
GET /productos
POST /pedidosPOST /pago
```

---

## Canales

Se analizaron canales (*channels*) como mecanismo de comunicación entre goroutines.

Sin embargo, el proyecto resolvió sus requerimientos*mediante sincronización basada en mutex, ya que la necesidad principal consistía en proteger estructuras compartidas.

---
## Servicios Web

Se desarrolló una API REST mediante:

```go
net/http
```

La lógica de negocio se reutilizó completamente utilizando handlers especializados.

### Servicios Implementados

#### Usuarios

```http
GET /usuarios
POST /usuarios
```

#### Productos

```http
GET /productos
POST /productos
PUT /productos
DELETE /productos
```

#### Pedidos

```http
GET /pedidos
GET /p*dido?id=1001
POST /pedido
```

#### Pagos

```http
POST /pago
```

#### Envíos

```http
GET /envio?id=1001
```

Total implementado:

```text
11 Servicios REST JSON
```

---

## Serialización de Datos

Se utilizó:

```go
encoding/json
```

para transformar estructuras Go en respuestas JSON.

Se implementaron DTOs para preservar la encapsulación.

```go
UsuarioDTO
ProductoDTO
PedidoDTO
TransaccionDTO
```

---

## Testing

### Pruebas Unitarias
*Archivos:

```text
tests/usuarios_test.go
tests/productos_test.go
tests/pedidos_test.go
tests/usuarios_handler_test.go
```

Ejecución:

```hash
go test ./...
```

Resultado:

```text
PASS
```

### Pruebas de Concurrencia

Ejecución:

```bash
go test -race ./...
```

Resultato:

```text
PASS
```

No se detectaron condiciones de carrera.

---

### Pruebas de Integración

Se validaron los endpoints mediante Postman.

Servicios probados:

```http
GET /usuarios
POST /usuarios

GET /productos
POST /productos
PUT /productos
DELETE /productos

GET /pedidos*POST /pedido

POST /pago

GET /envio?id=1001
```

---

# Compilación * Ejecución

## Compilar el Proyecto

```bash
go build ./...
```

## Ejecutar Aplicación de Consola

```bash
go run main.go
```

## Ejecutar API REST

```bash
go run cmd/server.go
```

---

# Tecnologías Utilizadas

```text
Go (Golang)
net/http
ncoding/json
sync.RWMutex
testing
httptest
Postman
GitHub
GitHub Codespaces
```

---

# Conclusiones

1. La transformación de una aplicación de consola a una API REST permitió reutilizar toda la lógica de negocio desarrollada previamente, manteniendo una arquitectura modular y escalable.

2. La implementación de interfaces y polimorfismo mediante `MetodoPago` facilitó la incorporación de diferentes medios de pago sin modificar la lógica principal del sistema.

3. El uso de `sync.RWMutex` permitió proteger adecuadamente los recursos compartidos y garantizar la integridad de la información ante múltiples solicitudes concurrentes.

4. La utilización de JSON, servicios REST y pruebas automatizadas permitió construir una solución robusta, preparada para futuras integraciones con aplicaciones web y móviles.
