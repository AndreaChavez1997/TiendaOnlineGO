package tests

import (
	"testing"

	"github.com/AndreaChavez1997/AprendizajeAutonomo1ACH/usuarios"
)

// Verifica la creación correcta de un usuario.
func TestCrearUsuario(t *testing.T) {

	u, err := usuarios.NewUsuario(
		"Andrea",
		"andrea@correo.com",
		"Cliente",
	)

	if err != nil {
		t.Fatalf("No se esperaba error: %v", err)
	}

	if u.Nombre() != "Andrea" {
		t.Errorf(
			"Se esperaba Andrea, se obtuvo %s",
			u.Nombre(),
		)
	}
}