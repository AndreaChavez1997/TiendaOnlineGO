package usuarios

// UsuarioDTO define la estructura JSON que será enviada al cliente.
type UsuarioDTO struct {
	Nombre string `json:"nombre"`
	Email  string `json:"email"`
	Rol    string `json:"rol"`
	Activo bool   `json:"activo"`
}

// ToDTO convierte un Usuario encapsulado a un DTO serializable.
func (u *Usuario) ToDTO() UsuarioDTO {
	return UsuarioDTO{
		Nombre: u.Nombre(),
		Email:  u.Email(),
		Rol:    u.Rol(),
		Activo: u.Activo(),
	}
}
