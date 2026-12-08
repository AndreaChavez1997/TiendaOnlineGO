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
