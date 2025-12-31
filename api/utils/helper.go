package utils

import (
	"encoding/json"
	"net/http"
)

// helper que funciona para escribir en json
func WriteJSON(w http.ResponseWriter, status int, payload any) {

	// Definimos los headers
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	// Codificamos el json
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// Validador de rutas
func ValidPath(w http.ResponseWriter,r *http.Request, allowedPaths ...string) bool{
    
	// Recorremos las rutas permitidas
	for _, path := range allowedPaths {
		if r.URL.Path == path {
			return true
		}
	}

	return false
}