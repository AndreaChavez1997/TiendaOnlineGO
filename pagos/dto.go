package pagos

// TransaccionDTO representa la información de pago y envío
// que será expuesta mediante la API REST.
type TransaccionDTO struct {
	IDPedido    int     `json:"idPedido"`
	Cliente     string  `json:"cliente"`
	Monto       float64 `json:"monto"`
	Metodo      string  `json:"metodo"`
	EstadoEnvio string  `json:"estadoEnvio"`
}