package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
)

type commandRequest struct {
	Command string `json:"command"`
}

type goDiskResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

func parseCommand(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}

	var req commandRequest

	err := json.NewDecoder(r.Body).Decode(&req)


	if err != nil {
		http.Error(w, "Error al leer el JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	commands := strings.Split(req.Command, "\n")

	for _, cmd := range commands {
		fmt.Println("Comando recibido:", cmd)
	}

	response := goDiskResponse{
		Status:  "success",
		Message: "Comando recibido: " + req.Command,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK) // 200 Ok
	json.NewEncoder(w).Encode(response)
}

func main() {
	// definir ruta y asignar handler
	http.HandleFunc("/parseCommand", parseCommand)

	fmt.Println("Servidor corriendo en el puerto 8080...")

	// iniciar servidor
	log.Fatal(http.ListenAndServe(":8080", nil))
}