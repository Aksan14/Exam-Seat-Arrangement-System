package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

const ServerPort = ":8080"

func main() {
	mux := http.NewServeMux()

	// Daftarkan endpoint API
	mux.HandleFunc("/api/generate", corsMiddleware(handleGenerate))
	mux.HandleFunc("/api/validate", corsMiddleware(handleValidate))
	mux.HandleFunc("/api/health", corsMiddleware(handleHealth))

	// Serve file statis frontend
	fs := http.FileServer(http.Dir("../frontend"))
	mux.Handle("/", fs)

	fmt.Printf("  Server: http://localhost%s\n", ServerPort)

	log.Fatal(http.ListenAndServe(ServerPort, mux))
}

// corsMiddleware menambahkan header CORS agar frontend bisa akses API
func corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next(w, r)
	}
}
// cek statis server
func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":    "ok",
		"message":   "Server berjalan normal",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// handleGenerate - proses penyusunan tempat duduk dengan backtracking
// POST /api/generate
// Body: {students: [], rows: int, cols: int}
func handleGenerate(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method tidak diizinkan", http.StatusMethodNotAllowed)
		return
	}

	var req SeatingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendErrorResponse(w, "Format data tidak valid: "+err.Error())
		return
	}

	if err := validateRequest(req); err != nil {
		sendErrorResponse(w, err.Error())
		return
	}

	result := solveSeating(req)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// handleValidate - validasi susunan kursi yang sudah ada
// POST /api/validate
func handleValidate(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method tidak diizinkan", http.StatusMethodNotAllowed)
		return
	}

	var req ValidationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendErrorResponse(w, "Format data tidak valid: "+err.Error())
		return
	}

	isValid, conflicts := validateSeatingArrangement(req.Seats, req.Rows, req.Cols)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ValidationResponse{
		Valid:     isValid,
		Conflicts: conflicts,
	})
}

// sendErrorResponse - kirim response error dalam format JSON
func sendErrorResponse(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	json.NewEncoder(w).Encode(SeatingResponse{
		Success: false,
		Message: message,
	})
}

// validateRequest - validasi input sebelum diproses
func validateRequest(req SeatingRequest) error {
	if len(req.Students) == 0 {
		return fmt.Errorf("data mahasiswa kosong")
	}

	if req.Rows <= 0 || req.Cols <= 0 {
		return fmt.Errorf("ukuran ruangan tidak valid")
	}

	totalSeats := req.Rows * req.Cols
	if len(req.Students) != totalSeats {
		return fmt.Errorf("jumlah mahasiswa (%d) tidak sesuai dengan kapasitas (%d kursi)",
			len(req.Students), totalSeats)
	}

	return nil
}
