**********************************************   Sistema de Gestión de E-commerce GO    ***************************************************

# Sistema de Gestión de E-commerce en Go — Tienda Online Andy

## Objetivo
Desarrollar un Sistema de Gestión de E-commerce para una tienda de ropa utilizando programación estructurada y orientada a objetos en el lenguaje Go, permitiendo administrar usuarios, productos, compras, pagos y envíos mediante control de acceso por roles (**Administrador** y **Cliente**) para optimizar los procesos de venta en línea.

---

## Arquitectura del Proyecto
El sistema se organiza en paquetes independientes según su responsabilidad:
* `main.go`: Punto de entrada, lectura interactiva por consola y control de acceso por roles.
* `usuarios/usuarios.go`: Gestión de registro, autenticación y consulta de usuarios (`Administrador` y `Cliente`).
* `productos/productos.go`: Control de inventario y catálogo de prendas (registrar, consultar, actualizar y eliminar).
* `compras/compras.go`: Administración del carrito de compras y generación de pedidos.
* `pagos/pagos.go`: Procesamiento polimórfico de pagos, envío de notificaciones al correo y seguimiento de envíos.

---

## Decisiones de Diseño

### Elección de Entidades (`structs`)
Se modelaron entidades cohesivas que separan los datos individuales de la gestión global de colecciones:
* **`usuarios.Usuario` y `usuarios.GestorUsuarios`**: Separan los atributos personales de cada usuario (nombre, correo, rol, estado de sesión) de la administración centralizada del registro.
* **`productos.Producto` y `productos.Inventario`**: Permiten encapsular reglas de negocio propias de cada prenda (precio positivo y control de stock) manteniendo un catálogo unificado.
* **`compras.Carrito` y `compras.Pedido`**: Diferencian la etapa temporal de selección de productos de una orden de compra confirmada con identificador y estado propio.
* **`pagos.GestorPagos` y `pagos.Transaccion`**: Centralizan el historial de cobros y el seguimiento logístico de los envíos.

### Elección de Estructuras de Datos (`slice` vs. `map`)
* **Uso de `map` (`map[string]*Usuario` y `map[string]*Producto`):** Se eligieron mapas en `GestorUsuarios` e `Inventario` porque la operación principal es la **búsqueda, actualización y eliminación directa por clave única** (nombre de usuario o nombre del producto) en tiempo constante $O(1)$, evitando recorrer listas completas y previniendo duplicados.
* **Uso de `slice` (`[]*productos.Producto` y `[]*Transaccion`):** Se eligieron slices en `Carrito` y `GestorPagos` porque **importa el orden secuencial y cronológico** en que el cliente agrega prendas al carrito o en que se registran los pagos realizados.

### Receptores de Valor vs. Receptores de Puntero
* **Receptores de Puntero (`*Usuario`, `*Producto`, `*Carrito`, `*Pedido`, `*GestorPagos`):** Se utilizaron en todos los métodos que modifican el estado interno del struct (`IniciarSesion`, `CerrarSesion`, `SetEmail`, `SetPrecio`, `SetStock`, `DescontarStock`, `AgregarAlCarrito`, `EliminarDelCarrito`, `SetEstado`), garantizando que los cambios persistan en la instancia original en memoria y evitando copias innecesarias.
* **Receptores de Valor (`Usuario`, `Producto`, `Carrito`, `Pedido`, `GestorPagos`):** Se aplicaron en métodos de solo lectura y cálculo (`Nombre()`, `Precio()`, `Stock()`, `CalcularTotal()`, `MostrarCarrito()`, `ConsultarEnvio()`), asegurando que las consultas no alteren el estado de los datos.

---

## Aplicación de Contenidos por Semana

### SEMANA 1: Fundamentos de Go
* **Sintaxis:** Se aplicó el tipado estático de Go, inferencia con declaración corta (`:=`) y convenciones de visibilidad mediante mayúsculas (exportado) y minúsculas (encapsulado).
* **Condicionales (`if / else`, `switch`):** En `main.go` se valida el rol del usuario mediante `if usuarioActual.Rol() == "Administrador"` para restringir estrictamente las opciones del menú según el perfil autenticado. Los menús interactivos usan `switch` para enrutar cada operación.
* **Estructuras de control de flujo iterativo (`for`):** Se emplean ciclos `for` infinitos para mantener activas las sesiones de usuario y bucles `for ... range` para recorrer mapas y slices en las consultas de inventario, usuarios y carrito.

### SEMANA 2: Manejo de Funciones y Paquetes
* **Funciones, creación, declaración y llamado:** Cada tarea del sistema se dividió en funciones y métodos pequeños con responsabilidades claras, como `leerTexto` en `main.go` para capturar entradas limpias desde consola.
* **Tipos de funciones:** Se desarrollaron funciones con múltiples valores de retorno (dato + `error`), funciones auxiliares internas (`menuAdministrador`, `menuCliente`) y métodos públicos exportados.
* **Importar, modificar y optimizar el código con su uso:** La separación en cuatro paquetes locales (`usuarios`, `productos`, `compras`, `pagos`) evita duplicación de código y facilita el mantenimiento independiente de cada módulo.

### SEMANA 3: Estructuras de Datos y Objetos (Arrays, Slices, Maps)
* **Manejo de Arrays:** Se contempló el uso de arreglos de tamaño fijo para colecciones estáticas predefinidas (como las categorías base de ropa de la tienda).
* **Manejo de Slices:** Implementados en `Carrito` y `GestorPagos` para mantener colecciones dinámicas ordenadas, aplicando rebanado (`append(c.items[:i], c.items[i+1:]...)`) al eliminar un producto del carrito.
* **Manejo de Maps:** Implementados en `GestorUsuarios` e `Inventario` para indexar registros por nombre y utilizar la función nativa `delete` al eliminar productos del catálogo.

### SEMANA 4: Objetos en Go
* **Structs:** Definición de estructuras de datos propias para modelar cada entidad del e-commerce.
* **Métodos y funciones:** Transformación de las funciones procedimentales en métodos asociados a sus respectivos structs mediante receptores de valor o de puntero según corresponda.
* **Constructores:** Implementación de funciones constructoras (`NewUsuario`, `NewProducto`, `NewCarrito`, `NewPagoTarjeta`, `NewPagoTransferencia`, `NewGestorUsuarios`, `NewInventario`, `NewGestorPagos`) que inicializan estructuras internas (`make`) y validan los datos iniciales.

### SEMANA 5: Programación Orientada a Objetos (Encapsulación y Manejo de Errores)
* **Encapsulación:** Todos los atributos de los structs inician con letra minúscula (no exportados), impidiendo alteraciones directas desde fuera del paquete. Su lectura se realiza mediante getters idiomáticos de Go (`Nombre()`, `Email()`, `Precio()`, `Stock()`, `Estado()`).
* **Métodos setter:** Se crearon setters con receptor de puntero y validación estricta: `SetPrecio` (impide valores menores o iguales a cero), `SetStock` (impide inventario negativo), `SetEmail` (valida formato con `@`) y `SetEstado` (impide estados vacíos).
* **Manejo de errores:** Todas las operaciones que pueden fallar (stock insuficiente, producto inexistente, carrito vacío, montos inválidos) devuelven `error`. Quien invoca cada función verifica explícitamente `if err != nil` para informar al usuario sin interrumpir la ejecución del programa.

### SEMANA 6: Interfaces y Polimorfismo
* **Creación de la interfaz:** En el paquete `pagos` se definió la interfaz `MetodoPago`, estableciendo el contrato para procesar un cobro, identificar el medio de pago y enviar una notificación al correo electrónico del cliente:
  ```go
  type MetodoPago interface {
      ProcesarPago(monto float64) error
      EnviarNotificacionCorreo(email string, monto float64) error
      NombreMetodo() string
  }
  ```
* **Implementación:** Se crearon dos structs concretos que implementan la interfaz `MetodoPago`:
  * `PagoTarjeta`: Valida la tarjeta, aprueba el cobro y envía al correo un comprobante con los últimos 4 dígitos.
  * `PagoTransferencia`: Valida el banco y número de referencia, confirma la transacción y envía al correo la constancia bancaria.
* **Polimorfismo mediante interfaces:** El método `GestorPagos.RegistrarPago(..., metodo MetodoPago)` recibe la interfaz como parámetro y ejecuta de forma polimórfica tanto el cobro como el envío de la notificación por correo, permitiendo incorporar nuevos métodos de pago en el futuro sin modificar el gestor.

---

## Compilación y Ejecución
Para compilar todos los paquetes del proyecto:
```bash
go build ./...
```

Para ejecutar la aplicación en consola:
```bash
go run main.go
```

