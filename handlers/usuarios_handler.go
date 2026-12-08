package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/AndreaChavez1997/AprendizajeAutonomo1ACH/usuarios"
)

type UsuarioHandler struct {
	Gestor *usuarios.GestorUsuarios
}

func NewUsuarioHandler(
	g *usuarios.GestorUsuarios,
) *UsuarioHandler {

	return &UsuarioHandler{
		Gestor: g,
	}
}

// GET /usuarios
func (h *UsuarioHandler) GetUsuarios(
	w http.ResponseWriter,
	r *http.Request,
) {

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	var respuesta []usuarios.UsuarioDTO

	for _, usuario := range h.Gestor.ObtenerTodos() {

		respuesta = append(
			respuesta,
			usuario.ToDTO(),
		)
	}

	json.NewEncoder(w).Encode(respuesta)
}

// POST /usuarios
func (h *UsuarioHandler) CrearUsuario(
	w http.ResponseWriter,
	r *http.Request,
) {

	type UsuarioRequest struct {
		Nombre string `json:"nombre"`
		Email  string `json:"email"`
		Rol    string `json:"rol"`
	}

	var req UsuarioRequest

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

	usuario, err := usuarios.NewUsuario(
		req.Nombre,
		req.Email,
		req.Rol,
	)

	if err != nil {

		http.Error(
			w,
			err.Error(),
			http.StatusBadRequest,
		)

		return
	}

	err = h.Gestor.Registrar(usuario)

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

	w.WriteHeader(
		http.StatusCreated,
	)

	json.NewEncoder(w).Encode(
		usuario.ToDTO(),
	)
}
