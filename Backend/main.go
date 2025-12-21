package main

import (
	analyzer "Backend/analyzer"
	global "Backend/global"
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
	Status  string   `json:"status"`
	Message string   `json:"message"`
	Results []string `json:"results"`
}

func parseCommand(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-	Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req commandRequest

	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		http.Error(w, "error reading JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	commands := strings.Split(req.Command, "\n")

	var results []string

	for _, raw := range commands {
		cmd := strings.ReplaceAll(raw, "\r", "")
		cmd = strings.TrimSpace(cmd)
		if cmd == "" {
			continue
		}
		result, err := analyzer.Lexer(cmd)
		if err != nil {
			results = append(results, "error in command -> '"+cmd+"': "+err.Error())
			continue
		}
		if result == "" {
			continue
		}
		results = append(results, result)
	}

	response := goDiskResponse{
		Results: results,
		Status:  "success",
		Message: "command received: " + req.Command,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK) // 200 Ok
	json.NewEncoder(w).Encode(response)
}

func main() {
	global.GetAllMountedPartitionsFromFiles()
	// definir ruta y asignar handler
	http.HandleFunc("/parseCommand", parseCommand)

	fmt.Println("server running on port 8080...")

	// iniciar servidor
	log.Fatal(http.ListenAndServe(":8080", nil))
}
