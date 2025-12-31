package main

import (
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"

	"github.com/K31NER/go-ratelimiter/middleware"
)

var(
	backend string = "http://localhost:8000"
    request int = 10 )

func main() {
	// Mensajes de incio
	fmt.Print("RateLiminter iniciado \nCorriendo en http://localhost:8080\n")
    fmt.Printf("Apuntando a %s \n",backend)
	fmt.Printf("Maximo de %d solicitudes por minuto \n",request)

	// Definimos el backend objetivo
	target, _ := url.Parse(backend)
    
	// Pasamos el backend al reverseproxy
	proxy := httputil.NewSingleHostReverseProxy(target)
    
	// Instancioamos nuestro ratelimiter
	hadler := middleware.Ratelimiter(proxy,request)
    
	// Arancamos el servidor
	http.ListenAndServe(":8080",hadler)
}