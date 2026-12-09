package tests

import (
	"testing"

	"github.com/AndreaChavez1997/AprendizajeAutonomo1ACH/compras"
	"github.com/AndreaChavez1997/AprendizajeAutonomo1ACH/usuarios"
)

// Verifica que un pedido sea creado correctamente.
func TestCrearPedido(t *testing.T) {

	cliente, _ := usuarios.NewUsuario(
		"Valery",
		"valery@correo.com",
		"Cliente",
	)

	pedido, err := compras.NewPedido(
		1001,
		cliente,
		75.50,
	)

	if err != nil {
		t.Fatalf("No se esperaba error: %v", err)
	}

	if pedido.ID() != 1001 {
		t.Errorf("ID incorrecto")
	}
}