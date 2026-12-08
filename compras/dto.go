package compras

// PedidoDTO representa la respuesta JSON enviada al cliente.
type PedidoDTO struct {
	ID      int     `json:"id"`
	Cliente string  `json:"cliente"`
	Total   float64 `json:"total"`
	Estado  string  `json:"estado"`
}

// ToDTO transforma una entidad Pedido a JSON.
func (p *Pedido) ToDTO() PedidoDTO {

	return PedidoDTO{
		ID:      p.ID(),
		Cliente: p.Cliente().Nombre(),
		Total:   p.Total(),
		Estado:  p.Estado(),
	}
}
