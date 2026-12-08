package main

import (
	"log"
	"net/http"

	"github.com/AndreaChavez1997/AprendizajeAutonomo1ACH/handlers"
	"github.com/AndreaChavez1997/AprendizajeAutonomo1ACH/usuarios"
)

func main() {

	gestorUsuarios := usuarios.NewGestorUsuarios()

	andrea, _ := usuarios.NewUsuario(
		"Andrea",
		"andrea@tiendaandy.com",
		"Administrador",
	)

	valery, _ := usuarios.NewUsuario(
		"Valery",
		"valery@correo.com",
		"Cliente",
	)

	_ = gestorUsuarios.Registrar(andrea)
	_ = gestorUsuarios.Registrar(valery)

	usuarioHandler := handlers.NewUsuarioHandler(
		gestorUsuarios,
	)

	http.HandleFunc(
		"/usuarios",
		usuarioHandler.GetUsuarios,
	)

	log.Println(
		"Servidor iniciado en puerto 8080",
	)

	log.Fatal(
		http.ListenAndServe(
			":8080",
			nil,
		),
	)
}
