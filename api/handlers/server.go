package handlers

import (
	"api/utils"
	"net/http"
	"strconv"
)

// Mock de la DB
var Users = map[int]string{
	1:"Keiner",
	2:"Maria",
	3:"Andres",
	4:"Lucia",
	5:"Isabella",
}

// Definimos los manejadores

func HealthHandler(w http.ResponseWriter, r *http.Request) {
	
	// Validamos las rutas
	if !utils.ValidPath(w,r,"/health","/health/"){
		http.NotFound(w,r)
		return
	}

	// Pasamos el json que vamos a enviar
	response := map[string]string{
		"health": "Service is running",
	}
	utils.WriteJSON(w, http.StatusOK, response)
}

func ReadAllUserHandler(w http.ResponseWriter, r *http.Request) {
    
	// Validamos la ruta
	if !utils.ValidPath(w,r,"/users","/users/"){
		http.NotFound(w,r)
		return
	}

	// Obtenemos todos los usuarios
	response := Users

	utils.WriteJSON(w, http.StatusOK, response)
}

func ReadUserhandler(w http.ResponseWriter, r *http.Request){

	// Obtenemos el id
	idstring:= r.PathValue("id")
    
	// Convertimos a int
	id, err := strconv.Atoi(idstring)
    
	// Validamos si se puede convertir
	if err != nil{
		// Definimos el mensaje de error
		errorMessage := map[string]string{
			"error":"el id de ser solo numeros enteros",
		}

		utils.WriteJSON(w,http.StatusBadRequest,errorMessage)
		return
	}
    
	// Buscamos el usuario
	user,exist := Users[id]
    
	// Validamos si lo encontro
	if !exist{
		// Definimos el mensaje de error
		errorMessage := map[string]string{
			"error":"No se encotro usuario",
		}
		utils.WriteJSON(w,http.StatusNotFound,errorMessage)
		return
	}
	
	// Creamos el json de respuesta
    response := map[int]string{
		id : user,
	}	
	utils.WriteJSON(w,http.StatusOK,response)
}