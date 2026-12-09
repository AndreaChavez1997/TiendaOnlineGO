// Package usuarios gestiona el registro, autenticación y consulta de administradores y clientes.
package usuarios

import (
	"errors"
	"fmt"
	"strings"
	"sync"
)

// Sus campos están encapsulados (minúscula) para garantizar validaciones mediante constructores y setters.
type Usuario struct {
	nombre string
	email  string
	rol    string
	activo bool
}

// NewUsuario valida nombre, formato básico de correo y rol antes de crear el Usuario.
func NewUsuario(nombre, email, rol string) (*Usuario, error) {
	if strings.TrimSpace(nombre) == "" {
		return nil, errors.New("el nombre del usuario no puede estar vacío")
	}
	if !strings.Contains(email, "@") {
		return nil, errors.New("el correo electrónico debe ser válido (contener '@')")
	}
	if rol != "Administrador" && rol != "Cliente" {
		return nil, errors.New("rol inválido: debe ser 'Administrador' o 'Cliente'")
	}
	return &Usuario{
		nombre: nombre,
		email:  email,
		rol:    rol,
		activo: false,
	}, nil
}

// Getters estilo Go
func (u Usuario) Nombre() string { return u.nombre }
func (u Usuario) Email() string  { return u.email }
func (u Usuario) Rol() string    { return u.rol }
func (u Usuario) Activo() bool   { return u.activo }

// SetEmail actualiza el correo validando su formato (receptor puntero para mutar el estado).
func (u *Usuario) SetEmail(nuevoEmail string) error {
	if !strings.Contains(nuevoEmail, "@") {
		return errors.New("correo inválido")
	}
	u.email = nuevoEmail
	return nil
}

// IniciarSesion marca al usuario como activo en el sistema.
func (u *Usuario) IniciarSesion() {
	u.activo = true
}

// CerrarSesion marca al usuario como inactivo al salir de su menú.
func (u *Usuario) CerrarSesion() {
	u.activo = false
}

// GestorUsuarios almacena los usuarios en un map indexado por nombre para búsquedas rápidas O(1).
type GestorUsuarios struct {
	mu        sync.RWMutex
	registros map[string]*Usuario
}

// NewGestorUsuarios inicializa el mapa interno.
func NewGestorUsuarios() *GestorUsuarios {
	return &GestorUsuarios{
		registros: make(map[string]*Usuario),
	}
}

// Registrar añade un usuario verificando que no exista duplicado.
func (g *GestorUsuarios) Registrar(u *Usuario) error {

	g.mu.Lock()
	defer g.mu.Unlock()

	if u == nil {
		return errors.New("usuario nulo")
	}

	if _, existe := g.registros[u.Nombre()]; existe {
		return fmt.Errorf(
			"el usuario '%s' ya está registrado",
			u.Nombre(),
		)
	}

	g.registros[u.Nombre()] = u

	return nil
}

// BuscarPorNombre recupera un usuario del map o retorna error si no existe.
func (g *GestorUsuarios) BuscarPorNombre(
	nombre string,
) (*Usuario, error) {

	g.mu.RLock()
	defer g.mu.RUnlock()

	u, existe := g.registros[nombre]

	if !existe {
		return nil, fmt.Errorf(
			"usuario '%s' no encontrado",
			nombre,
		)
	}

	return u, nil
}

// ConsultarUsuarios lista todos los usuarios registrados con su rol y correo.
func (g GestorUsuarios) ConsultarUsuarios() {
	fmt.Println("--- Lista de Usuarios Registrados ---")
	for _, u := range g.registros {
		fmt.Printf("  • %s | Correo: %s | Rol: %s | Activo: %t\n", u.Nombre(), u.Email(), u.Rol(), u.Activo())
	}
}
func (g *GestorUsuarios) ObtenerTodos() []*Usuario {

	g.mu.RLock()
	defer g.mu.RUnlock()

	lista := make([]*Usuario, 0)

	for _, usuario := range g.registros {
		lista = append(lista, usuario)
	}

	return lista
}
