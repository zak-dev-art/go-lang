package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

type HelloResponse struct {
	Message  string `json:"message"`
	Language string `json:"language"`
	Version  string `json:"version"`
}

type TimeResponse struct {
	CurrentTime string `json:"current_time"`
	Timezone    string `json:"timezone"`
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	response := HelloResponse{
		Message:  "Hello from Go!",
		Language: "Golang",
		Version:  "1.21",
	}
	json.NewEncoder(w).Encode(response)
}

func timeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	done := make(chan bool)
	go func() {
		time.Sleep(100 * time.Millisecond)
		done <- true
	}()
	<-done
	
	response := TimeResponse{
		CurrentTime: time.Now().UTC().Format(time.RFC3339),
		Timezone:    "UTC",
	}
	json.NewEncoder(w).Encode(response)
}

func main() {
	http.HandleFunc("/hello", helloHandler)
	http.HandleFunc("/time", timeHandler)
	
	fmt.Println("🚀 Server starting on http://localhost:8080")
	fmt.Println("📡 Endpoints available:")
	fmt.Println("   - GET /hello")
	fmt.Println("   - GET /time")
	
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("Server failed:", err)
	}
}
