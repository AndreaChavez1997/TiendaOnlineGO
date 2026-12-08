package productos

// ProductoDTO representa la estructura que será enviada como JSON.
// Se usa porque los atributos del struct Producto están encapsulados
// (son privados) y no pueden serializarse directamente.
type ProductoDTO struct {
	Nombre    string  `json:"nombre"`
	Categoria string  `json:"categoria"`
	Precio    float64 `json:"precio"`
	Stock     int     `json:"stock"`
}

// ToDTO transforma un Producto interno a un DTO público.
func (p *Producto) ToDTO() ProductoDTO {
	return ProductoDTO{
		Nombre:    p.Nombre(),
		Categoria: p.Categoria(),
		Precio:    p.Precio(),
		Stock:     p.Stock(),
	}
}
