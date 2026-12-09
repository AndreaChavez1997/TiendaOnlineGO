package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/AndreaChavez1997/AprendizajeAutonomo1ACH/pagos"
)

// PagoHandler conecta las solicitudes web
// con el módulo de pagos.
type PagoHandler struct {
	Gestor *pagos.GestorPagos
}

// NewPagoHandler crea una nueva instancia del handler.
func NewPagoHandler(
	gestor *pagos.GestorPagos,
) *PagoHandler {

	return &PagoHandler{
		Gestor: gestor,
	}
}

// RegistrarPago atiende:
//
// POST /pago
//
// Este endpoint registra un pago utilizando
// la interfaz MetodoPago.
//
// Dependiendo del método seleccionado,
// se utilizará PagoTarjeta o PagoTransferencia.
func (h *PagoHandler) RegistrarPago(
	w http.ResponseWriter,
	r *http.Request,
) {

	type PagoRequest struct {
		IDPedido int     `json:"idPedido"`
		Cliente  string  `json:"cliente"`
		Email    string  `json:"email"`
		Monto    float64 `json:"monto"`
		Metodo   string  `json:"metodo"`
	}

	var req PagoRequest

	err := json.NewDecoder(
		r.Body,
	).Decode(&req)

	if err != nil {

		http.Error(
			w,
			"JSON inválido",
			http.StatusBadRequest,
		)

		return
	}

	var metodoPago pagos.MetodoPago

	switch req.Metodo {

	case "tarjeta":

		metodoPago, err = pagos.NewPagoTarjeta(
			"1234123412341234",
			req.Cliente,
		)

	case "transferencia":

		metodoPago, err = pagos.NewPagoTransferencia(
			"Pichincha",
			"REF001",
		)

	default:

		http.Error(
			w,
			"Método de pago no válido",
			http.StatusBadRequest,
		)

		return
	}

	if err != nil {

		http.Error(
			w,
			err.Error(),
			http.StatusBadRequest,
		)

		return
	}

	err = h.Gestor.RegistrarPago(
		req.IDPedido,
		req.Cliente,
		req.Email,
		req.Monto,
		metodoPago,
	)

	if err != nil {

		http.Error(
			w,
			err.Error(),
			http.StatusBadRequest,
		)

		return
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	w.WriteHeader(
		http.StatusCreated,
	)

	w.Write(
		[]byte(`{"mensaje":"Pago registrado correctamente"}`),
	)
}

// ConsultarEnvio atiende:
//
// GET /envio?id=1001
//
// Devuelve el estado asociado a un pedido pagado.
func (h *PagoHandler) ConsultarEnvio(
	w http.ResponseWriter,
	r *http.Request,
) {

	idStr := r.URL.Query().Get("id")

	idPedido, err := strconv.Atoi(idStr)

	if err != nil {

		http.Error(
			w,
			"ID inválido",
			http.StatusBadRequest,
		)

		return
	}

	transaccion, err := h.Gestor.ObtenerTransaccion(
		idPedido,
	)

	if err != nil {

		http.Error(
			w,
			err.Error(),
			http.StatusNotFound,
		)

		return
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	json.NewEncoder(w).Encode(
		transaccion.ToDTO(),
	)
}