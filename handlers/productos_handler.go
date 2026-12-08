package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/AndreaChavez1997/AprendizajeAutonomo1ACH/productos"
)

// ProductoHandler conecta las solicitudes HTTP
// con la lógica de negocio del Inventario.
type ProductoHandler struct {
	Inventario *productos.Inventario
}

// NewProductoHandler crea un nuevo handler asociado a un inventario.
func NewProductoHandler(
	inventario *productos.Inventario,
) *ProductoHandler {

	return &ProductoHandler{
		Inventario: inventario,
	}
}

// GetProductos maneja GET /productos.
// Devuelve todo el catálogo almacenado.
func (h *ProductoHandler) GetProductos(
	w http.ResponseWriter,
	r *http.Request,
) {

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	var respuesta []productos.ProductoDTO

	for _, producto := range h.Inventario.ObtenerTodos() {

		respuesta = append(
			respuesta,
			producto.ToDTO(),
		)
	}

	json.NewEncoder(w).Encode(respuesta)
}

// CrearProducto maneja POST /productos.
func (h *ProductoHandler) CrearProducto(
	w http.ResponseWriter,
	r *http.Request,
) {

	type ProductoRequest struct {
		Nombre    string  `json:"nombre"`
		Categoria string  `json:"categoria"`
		Precio    float64 `json:"precio"`
		Stock     int     `json:"stock"`
	}

	var req ProductoRequest

	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {

		http.Error(
			w,
			"JSON inválido",
			http.StatusBadRequest,
		)

		return
	}

	producto, err := productos.NewProducto(
		req.Nombre,
		req.Categoria,
		req.Precio,
		req.Stock,
	)

	if err != nil {

		http.Error(
			w,
			err.Error(),
			http.StatusBadRequest,
		)

		return
	}

	err = h.Inventario.RegistrarProducto(producto)

	if err != nil {

		http.Error(
			w,
			err.Error(),
			http.StatusConflict,
		)

		return
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(
		producto.ToDTO(),
	)
}

// ActualizarProducto maneja PUT /productos.
func (h *ProductoHandler) ActualizarProducto(
	w http.ResponseWriter,
	r *http.Request,
) {

	type Request struct {
		Nombre string  `json:"nombre"`
		Precio float64 `json:"precio"`
		Stock  int     `json:"stock"`
	}

	var req Request

	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {

		http.Error(
			w,
			"JSON inválido",
			http.StatusBadRequest,
		)

		return
	}

	err = h.Inventario.ActualizarProducto(
		req.Nombre,
		req.Precio,
		req.Stock,
	)

	if err != nil {

		http.Error(
			w,
			err.Error(),
			http.StatusNotFound,
		)

		return
	}

	w.WriteHeader(http.StatusOK)

	w.Write(
		[]byte(`{"mensaje":"Producto actualizado correctamente"}`),
	)
}

// EliminarProducto maneja DELETE /productos.
func (h *ProductoHandler) EliminarProducto(
	w http.ResponseWriter,
	r *http.Request,
) {

	type Request struct {
		Nombre string `json:"nombre"`
	}

	var req Request

	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {

		http.Error(
			w,
			"JSON inválido",
			http.StatusBadRequest,
		)

		return
	}

	err = h.Inventario.EliminarProducto(req.Nombre)

	if err != nil {

		http.Error(
			w,
			err.Error(),
			http.StatusNotFound,
		)

		return
	}

	w.Write(
		[]byte(`{"mensaje":"Producto eliminado correctamente"}`),
	)
}
