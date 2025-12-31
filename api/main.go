package main

import (
	"api/handlers"
	"api/middleware"
	"fmt"
	"log"
	"net/http"
	"time"
)

func main(){
	// Instancaiamos el servidor mux
	mux := http.NewServeMux()
    
	// Definimos las rutas
	mux.HandleFunc("GET /health/", handlers.HealthHandler)
	mux.HandleFunc("GET /users/", handlers.ReadAllUserHandler)
	mux.HandleFunc("GET /users/{id}", handlers.ReadUserhandler)

	
	// Pasamos el middleware
	logger := middleware.Logger(mux)

    // Definimos las configuracion del servidor
	server := &http.Server{
		Addr: ":8000",
		Handler: logger,
		ReadTimeout: 5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout: 60 * time.Second,
	}
    
	// arrancamos el servidor
	fmt.Print("Servidor corriendo en: \nhttp://localhost:8000 \n")

	log.Fatal(server.ListenAndServe())
}