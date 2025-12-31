package schemas

import "time"

// Definimos la estructura del cliente
type ClientData struct {
	Request  int       // Numero de request
	ExpireAt time.Time // Tiempo de expiración
}