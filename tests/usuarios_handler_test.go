package tests

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/AndreaChavez1997/AprendizajeAutonomo1ACH/handlers"
	"github.com/AndreaChavez1997/AprendizajeAutonomo1ACH/usuarios"
)

// Verifica que GET /usuarios responda correctamente.
func TestGetUsuarios(t *testing.T) {

	gestor := usuarios.NewGestorUsuarios()

	u, _ := usuarios.NewUsuario(
		"Andrea",
		"andrea@correo.com",
		"Administrador",
	)

	_ = gestor.Registrar(u)

	handler := handlers.NewUsuarioHandler(
		gestor,
	)

	req := httptest.NewRequest(
		http.MethodGet,
		"/usuarios",
		nil,
	)

	w := httptest.NewRecorder()

	handler.GetUsuarios(
		w,
		req,
	)

	if w.Code != http.StatusOK {
		t.Errorf(
			"Se esperaba 200, se obtuvo %d",
			w.Code,
		)
	}
}