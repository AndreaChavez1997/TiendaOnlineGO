// Package pagos gestiona el cobro polimórfico, envío de notificaciones por correo y seguimiento de envíos.
package pagos

import (
	"errors"
	"fmt"
	"sync"
)

// MetodoPago define el contrato polimórfico que todo método de pago debe implementar:
// procesar el cobro, identificarse y enviar una notificación al correo del cliente.
type MetodoPago interface {
	ProcesarPago(monto float64) error
	EnviarNotificacionCorreo(email string, monto float64) error
	NombreMetodo() string
}

// PagoTarjeta implementa MetodoPago para tarjetas de crédito o débito.
type PagoTarjeta struct {
	numeroTarjeta string
	titular       string
}

// NewPagoTarjeta valida los datos de la tarjeta antes de instanciarla.
func NewPagoTarjeta(numeroTarjeta, titular string) (*PagoTarjeta, error) {
	if len(numeroTarjeta) < 4 {
		return nil, errors.New("el número de tarjeta debe tener al menos 4 dígitos")
	}
	if titular == "" {
		return nil, errors.New("el titular de la tarjeta es obligatorio")
	}
	return &PagoTarjeta{
		numeroTarjeta: numeroTarjeta,
		titular:       titular,
	}, nil
}

// ProcesarPago simula la autorización bancaria con tarjeta.
func (pt PagoTarjeta) ProcesarPago(monto float64) error {
	if monto <= 0 {
		return errors.New("el monto a cobrar debe ser mayor a 0")
	}
	ultimos4 := pt.numeroTarjeta[len(pt.numeroTarjeta)-4:]
	fmt.Printf("[Pasarela Tarjeta] Cobro aprobado por $%.2f a tarjeta ****%s (%s)\n", monto, ultimos4, pt.titular)
	return nil
}

// EnviarNotificacionCorreo envía el voucher electrónico específico de pago con tarjeta.
func (pt PagoTarjeta) EnviarNotificacionCorreo(email string, monto float64) error {
	if email == "" {
		return errors.New("correo del destinatario vacío")
	}
	ultimos4 := pt.numeroTarjeta[len(pt.numeroTarjeta)-4:]
	fmt.Printf("[Correo -> %s] Comprobante enviado: Pago con Tarjeta (****%s) por $%.2f.\n", email, ultimos4, monto)
	return nil
}

// NombreMetodo retorna el nombre comercial del método.
func (pt PagoTarjeta) NombreMetodo() string { return "Tarjeta de Crédito/Débito" }

// PagoTransferencia implementa MetodoPago para transferencias bancarias.
type PagoTransferencia struct {
	banco      string
	referencia string
}

// NewPagoTransferencia valida banco y referencia.
func NewPagoTransferencia(banco, referencia string) (*PagoTransferencia, error) {
	if banco == "" || referencia == "" {
		return nil, errors.New("banco y referencia son obligatorios")
	}
	return &PagoTransferencia{
		banco:      banco,
		referencia: referencia,
	}, nil
}

// ProcesarPago valida el monto transferido.
func (ptr PagoTransferencia) ProcesarPago(monto float64) error {
	if monto <= 0 {
		return errors.New("el monto transferido debe ser mayor a 0")
	}
	fmt.Printf("[Pasarela Transferencia] Transferencia confirmada por $%.2f (%s - Ref: %s)\n", monto, ptr.banco, ptr.referencia)
	return nil
}

// EnviarNotificacionCorreo envía la confirmación bancaria al correo del cliente.
func (ptr PagoTransferencia) EnviarNotificacionCorreo(email string, monto float64) error {
	if email == "" {
		return errors.New("correo del destinatario vacío")
	}
	fmt.Printf("[Correo -> %s] Comprobante enviado: Transferencia %s (Ref: %s) por $%.2f.\n", email, ptr.banco, ptr.referencia, monto)
	return nil
}

// NombreMetodo retorna el nombre del método.
func (ptr PagoTransferencia) NombreMetodo() string { return "Transferencia Bancaria" }

// Transaccion almacena el registro de un pago exitoso y su estado de envío.
type Transaccion struct {
	idPedido    int
	cliente     string
	monto       float64
	metodo      string
	estadoEnvio string
}

// GestorPagos administra el historial cronológico (slice) de pagos y envíos.
type GestorPagos struct {
	mu            sync.RWMutex
	transacciones []*Transaccion
}

// NewGestorPagos inicializa el gestor de pagos.
func NewGestorPagos() *GestorPagos {

	return &GestorPagos{
		transacciones: make([]*Transaccion, 0),
	}
}

// RegistrarPago ejecuta polimórficamente tanto el cobro como el envío de la notificación por correo.
func (gp *GestorPagos) RegistrarPago(idPedido int, cliente, email string, monto float64, metodo MetodoPago) error {
	gp.mu.Lock()
defer gp.mu.Unlock()
	if metodo == nil {
		return errors.New("método de pago inválido")
	}
	if err := metodo.ProcesarPago(monto); err != nil {
		return err
	}
	if err := metodo.EnviarNotificacionCorreo(email, monto); err != nil {
		return fmt.Errorf("pago cobrado pero falló el envío de correo: %w", err)
	}

	gp.transacciones = append(gp.transacciones, &Transaccion{
		idPedido:    idPedido,
		cliente:     cliente,
		monto:       monto,
		metodo:      metodo.NombreMetodo(),
		estadoEnvio: "En preparación (Despacho programado en 24h)",
	})
	return nil
}

// ConsultarEnvio busca el estado logístico de un pedido específico.
func (gp *GestorPagos) ConsultarEnvio(
	idPedido int,
) error {

	gp.mu.RLock()
	defer gp.mu.RUnlock()

	for _, t := range gp.transacciones {

		if t.idPedido == idPedido {

			fmt.Printf(
				"[Envío Pedido #%d] Cliente: %s | Monto: $%.2f (%s) | Estado: %s\n",
				t.idPedido,
				t.cliente,
				t.monto,
				t.metodo,
				t.estadoEnvio,
			)

			return nil
		}
	}

	return fmt.Errorf(
		"no se encontró envío registrado para el pedido #%d",
		idPedido,
	)
}


// ObtenerTransaccion devuelve la transacción asociada a un pedido.
func (gp *GestorPagos) ObtenerTransaccion(
	idPedido int,
) (*Transaccion, error) {
	gp.mu.RLock()
	defer gp.mu.RUnlock()

	for _, t := range gp.transacciones {

		if t.idPedido == idPedido {
			return t, nil
		}
	}

	return nil, fmt.Errorf(
		"no existe una transacción para el pedido %d",
		idPedido,
	)
}

// ToDTO transforma una transacción interna
// en una respuesta JSON.
func (t *Transaccion) ToDTO() TransaccionDTO {

	return TransaccionDTO{
		IDPedido:    t.idPedido,
		Cliente:     t.cliente,
		Monto:       t.monto,
		Metodo:      t.metodo,
		EstadoEnvio: t.estadoEnvio,
	}
}