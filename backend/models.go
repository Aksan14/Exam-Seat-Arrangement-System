package main

/*
	MODEL DATA
	Struktur data untuk request dan response API
*/

// Student - data mahasiswa
type Student struct {
	Name  string `json:"name"`  // nama mahasiswa
	Kelas string `json:"kelas"` // kelas (misal: IF-A, IF-B)
}

// SeatingRequest - input untuk generate denah
type SeatingRequest struct {
	Students []Student `json:"students"` // daftar mahasiswa
	Rows     int       `json:"rows"`     // jumlah baris ruangan
	Cols     int       `json:"cols"`     // jumlah kolom ruangan
}

// SeatResult - data satu kursi dalam hasil
type SeatResult struct {
	Position int      `json:"position"` // index kursi (0 sampai total-1)
	Row      int      `json:"row"`      // nomor baris (1-based)
	Col      int      `json:"col"`      // nomor kolom (1-based)
	Student  *Student `json:"student"`  // mahasiswa yang menempati
}

// LogEntry - satu baris log proses backtracking
type LogEntry struct {
	Type    string `json:"type"`    // jenis: info, success, warning, error
	Message string `json:"message"` // pesan log
}

// SeatingResponse - output dari algoritma
type SeatingResponse struct {
	Success bool           `json:"success"` // berhasil atau gagal
	Message string         `json:"message"` // pesan hasil
	Seats   []SeatResult   `json:"seats"`   // daftar kursi hasil
	Logs    []LogEntry     `json:"logs"`    // log proses
	Stats   AlgorithmStats `json:"stats"`   // statistik algoritma
}

// AlgorithmStats - statistik eksekusi algoritma
type AlgorithmStats struct {
	TotalSteps     int     `json:"totalSteps"`     // total langkah
	BacktrackCount int     `json:"backtrackCount"` // jumlah backtrack
	ExecutionTime  float64 `json:"executionTime"`  // waktu eksekusi (ms)
	Rows           int     `json:"rows"`
	Cols           int     `json:"cols"`
	TotalStudents  int     `json:"totalStudents"`
}

// ValidationRequest - input untuk validasi susunan
type ValidationRequest struct {
	Seats []SeatResult `json:"seats"`
	Rows  int          `json:"rows"`
	Cols  int          `json:"cols"`
}

// Conflict - data konflik kursi bersebelahan
type Conflict struct {
	Position1 int    `json:"position1"` // posisi kursi pertama
	Position2 int    `json:"position2"` // posisi kursi kedua
	Class     string `json:"class"`     // kelas yang konflik
	Message   string `json:"message"`
}

// ValidationResponse - hasil validasi
type ValidationResponse struct {
	Valid     bool       `json:"valid"`     // valid atau tidak
	Conflicts []Conflict `json:"conflicts"` // daftar konflik
}
