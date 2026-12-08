package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/AndreaChavez1997/AprendizajeAutonomo1ACH/compras"
	"github.com/AndreaChavez1997/AprendizajeAutonomo1ACH/usuarios"
)

// PedidoHandler conecta las solicitudes HTTP con la lógica
// de negocio relacionada con los pedidos.
type PedidoHandler struct {
	Gestor *compras.GestorPedidos
}

// NewPedidoHandler crea una nueva instancia del handler.
func NewPedidoHandler(
	gestor *compras.GestorPedidos,
) *PedidoHandler {

	return &PedidoHandler{
		Gestor: gestor,
	}
}

// GetPedidos atiende:
//
// GET /pedidos
//
// Devuelve todos los pedidos registrados.
func (h *PedidoHandler) GetPedidos(
	w http.ResponseWriter,
	r *http.Request,
) {

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	var respuesta []compras.PedidoDTO

	for _, pedido := range h.Gestor.ObtenerTodos() {

		respuesta = append(
			respuesta,
			pedido.ToDTO(),
		)
	}

	json.NewEncoder(w).Encode(
		respuesta,
	)
}

// GetPedidoPorID atiende:
//
// GET /pedido?id=1001
//
// Devuelve un pedido específico.
func (h *PedidoHandler) GetPedidoPorID(
	w http.ResponseWriter,
	r *http.Request,
) {

	idStr := r.URL.Query().Get("id")

	if idStr == "" {

		http.Error(
			w,
			"Debe proporcionar un ID",
			http.StatusBadRequest,
		)

		return
	}

	id, err := strconv.Atoi(idStr)

	if err != nil {

		http.Error(
			w,
			"ID inválido",
			http.StatusBadRequest,
		)

		return
	}

	pedido, err := h.Gestor.BuscarPedido(id)

	if err != nil {

		http.Error(
			w,
			err.Error(),
			http.StatusNotFound,
		)

		return
	}

	json.NewEncoder(w).Encode(
		pedido.ToDTO(),
	)
}

// CrearPedido atiende:
//
// POST /pedido
//
// Este endpoint permite crear pedidos de prueba
// para demostrar el funcionamiento de la API.
//
// Más adelante puede conectarse directamente
// con Carrito y GenerarPedido().
func (h *PedidoHandler) CrearPedido(
	w http.ResponseWriter,
	r *http.Request,
) {

	type PedidoRequest struct {
		ID       int     `json:"id"`
		Cliente  string  `json:"cliente"`
		Email    string  `json:"email"`
		Total    float64 `json:"total"`
	}

	var req PedidoRequest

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

	cliente, err := usuarios.NewUsuario(
		req.Cliente,
		req.Email,
		"Cliente",
	)

	if err != nil {

		http.Error(
			w,
			err.Error(),
			http.StatusBadRequest,
		)

		return
	}

	pedido, err := compras.NewPedido(
		req.ID,
		cliente,
		req.Total,
	)

	if err != nil {

		http.Error(
			w,
			err.Error(),
			http.StatusBadRequest,
		)

		return
	}

	h.Gestor.RegistrarPedido(
		pedido,
	)

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	w.WriteHeader(
		http.StatusCreated,
	)

	json.NewEncoder(w).Encode(
		pedido.ToDTO(),
	)
}