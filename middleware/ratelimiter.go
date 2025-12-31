package middleware

import (
	"log"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/K31NER/go-ratelimiter/schemas"
)

// Variables globales
var (
	// Definimos el diccionario para almacenar IPs
	clients = make(map[string]*schemas.ClientData)

	mu      sync.Mutex
)

func Ratelimiter(next http.Handler, request int) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		// Obtenemos la direccion ip del cliente
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			log.Println("Error obteniendo IP:", err)
			return
		}
        
		// La almacenamos 
		ip := host

		// Obtenemos el tiempo
		now := time.Now()
        
		mu.Lock() // Bloqueamos por defecto
        
		// Obtenemos el cliente
		client, exist := clients[ip]
        
		// Validamos si existe / Reinicia en caso de que si	
		if !exist || now.After(client.ExpireAt) {
			clients[ip] = &schemas.ClientData{
				Request: 1,
				ExpireAt: now.Add(1 * time.Minute),
			}
			mu.Unlock() // Desbloqueamos
			next.ServeHTTP(w, r) // Pasamos la solicitud
			return
		}
		
		// Imprimos los logs
        log.Printf("IP: %s - Request %d",ip,client.Request )
        
		// Si existe le aumentamos las request
		client.Request++    
		
		// Validamos si no se paso del limite
		if client.Request > request{
			// Bloqueamos
			log.Printf("IP: %s Bloqueada",ip)

			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusTooManyRequests)
			w.Write([]byte("Demasiadas solicitudes, debe esperar un minuto"))
			mu.Unlock()
			return
		}

		mu.Unlock() // Desbloqueamos
		next.ServeHTTP(w, r)
	})
}