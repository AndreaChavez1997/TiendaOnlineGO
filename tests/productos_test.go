package tests

import (
	"testing"

	"github.com/AndreaChavez1997/AprendizajeAutonomo1ACH/productos"
)

// Verifica la creación correcta de un producto.
func TestCrearProducto(t *testing.T) {

	p, err := productos.NewProducto(
		"Blusa",
		"Blusas",
		35.0,
		10,
	)

	if err != nil {
		t.Fatalf("No se esperaba error: %v", err)
	}

	if p.Stock() != 10 {
		t.Errorf(
			"Stock esperado 10, obtenido %d",
			p.Stock(),
		)
	}
}