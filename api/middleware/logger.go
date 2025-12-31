package middleware

import (
	"log"
	"net/http"
	"time"
)

// Definimos el wrapper para escribir el codigo de estado
type responseWriterWrapper struct {
	http.ResponseWriter
	status int
}

// Metodo para escribir el header
func (rw *responseWriterWrapper) WriteHeader(statusCode int){
	rw.status = statusCode
	rw.ResponseWriter.WriteHeader(statusCode)
}

// Metodo para escribir el codido de estado
func (rw *responseWriterWrapper) Write(b []byte) (int, error){
    if rw.status == 0{
		rw.status = http.StatusOK
	}
	return rw.ResponseWriter.Write(b)
}

// Definimos el middleware de logs
func Logger(next http.Handler) http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        
		// Iniciamos el contador
		start := time.Now()
        
		// instanciomos el wrapper para obtner el estatus code
		wrapper := &responseWriterWrapper{
			ResponseWriter: w,
		}
        
		// continuamos el ciclo de la request usando el wrapper
		next.ServeHTTP(wrapper, r)
        
		// Calculamos el tiempo
		duration := time.Since(start)
        
		// mostramos los logs (milisegundos con decimales)
		ms := float64(duration.Nanoseconds()) / 1e6
		log.Printf("Method: %s - Path: %s - status: %d - time: %.3fms",
			r.Method,
			r.URL.Path,
			wrapper.status,
			ms,
		)
	})
}