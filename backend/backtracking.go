package main

import (
	"fmt"
	"time"
)

/*
	ALGORITMA BACKTRACKING
	Untuk penyusunan tempat duduk ujian

	Constraint: Mahasiswa dengan kelas yang sama tidak boleh bersebelahan
	(atas, bawah, kiri, kanan)

	Cara kerja:
	1. Mulai dari kursi posisi 0
	2. Coba tempatkan mahasiswa yang belum dipakai
	3. Cek apakah valid (tidak ada tetangga sekelas)
	4. Jika valid, lanjut ke kursi berikutnya (rekursi)
	5. Jika tidak ada yang cocok, mundur (backtrack)
	6. Ulangi sampai semua kursi terisi atau tidak ada solusi
*/

// BacktrackingSolver - menyimpan state algoritma
type BacktrackingSolver struct {
	students       []Student  // daftar mahasiswa
	seats          []*Student // array kursi (nil = kosong)
	used           []bool     // penanda mahasiswa sudah ditempatkan
	rows           int        // jumlah baris
	cols           int        // jumlah kolom
	stepCount      int        // counter langkah
	backtrackCount int        // counter backtrack
	logs           []LogEntry // log proses
}

// NewBacktrackingSolver - buat instance solver baru
func NewBacktrackingSolver(students []Student, rows, cols int) *BacktrackingSolver {
	totalSeats := rows * cols
	return &BacktrackingSolver{
		students:       students,
		seats:          make([]*Student, totalSeats),
		used:           make([]bool, len(students)),
		rows:           rows,
		cols:           cols,
		stepCount:      0,
		backtrackCount: 0,
		logs:           make([]LogEntry, 0),
	}
}

// addLog - tambah entry log
func (bs *BacktrackingSolver) addLog(logType, message string) {
	bs.logs = append(bs.logs, LogEntry{
		Type:    logType,
		Message: message,
	})
}

// solveSeating - fungsi utama untuk menjalankan backtracking
func solveSeating(req SeatingRequest) SeatingResponse {
	startTime := time.Now()

	solver := NewBacktrackingSolver(req.Students, req.Rows, req.Cols)

	solver.addLog("info", "Memulai algoritma backtracking...")
	solver.addLog("info", fmt.Sprintf("Total mahasiswa: %d, Ruangan: %dx%d",
		len(req.Students), req.Rows, req.Cols))

	// Ambil daftar kelas unik
	classMap := make(map[string]bool)
	for _, s := range req.Students {
		classMap[s.Kelas] = true
	}
	classes := make([]string, 0, len(classMap))
	for k := range classMap {
		classes = append(classes, k)
	}
	solver.addLog("info", fmt.Sprintf("Kelas: %v", classes))

	// Jalankan backtracking dari posisi 0
	success := solver.solve(0)

	executionTime := float64(time.Since(startTime).Microseconds()) / 1000.0

	response := SeatingResponse{
		Success: success,
		Logs:    solver.logs,
		Stats: AlgorithmStats{
			TotalSteps:     solver.stepCount,
			BacktrackCount: solver.backtrackCount,
			ExecutionTime:  executionTime,
			Rows:           req.Rows,
			Cols:           req.Cols,
			TotalStudents:  len(req.Students),
		},
	}

	if success {
		solver.addLog("success", fmt.Sprintf("BERHASIL! Solusi ditemukan dalam %.2fms", executionTime))
		solver.addLog("success", fmt.Sprintf("Total langkah: %d, Backtrack: %d",
			solver.stepCount, solver.backtrackCount))

		response.Message = "Berhasil menyusun denah. Tidak ada mahasiswa sekelas yang bersebelahan didepan maupun dibelakang."
		response.Seats = solver.buildSeatsResult()
		response.Logs = solver.logs
	} else {
		solver.addLog("error", fmt.Sprintf("GAGAL! Tidak ada solusi valid. Waktu: %.2fms", executionTime))
		response.Message = "Tidak dapat menemukan susunan yang valid. Coba ubah ukuran ruangan atau jumlah mahasiswa."
		response.Logs = solver.logs
	}

	return response
}

// solve - fungsi rekursif backtracking
// pos: posisi kursi yang akan diisi (0 sampai total-1)
// return: true jika berhasil, false jika gagal
func (bs *BacktrackingSolver) solve(pos int) bool {
	bs.stepCount++
	totalSeats := bs.rows * bs.cols

	// BASE CASE: semua kursi sudah terisi
	if pos == totalSeats {
		bs.addLog("success", fmt.Sprintf("[Langkah %d] Semua kursi terisi!", bs.stepCount))
		return true
	}

	row := pos/bs.cols + 1
	col := pos%bs.cols + 1

	// Coba setiap mahasiswa yang belum ditempatkan
	for i := 0; i < len(bs.students); i++ {
		if bs.used[i] {
			continue // skip yang sudah dipakai
		}

		student := bs.students[i]

		// Cek apakah posisi valid untuk mahasiswa ini
		valid, reason := bs.isValidPosition(pos, student.Kelas)

		if valid {
			// PLACE: tempatkan mahasiswa
			bs.seats[pos] = &bs.students[i]
			bs.used[i] = true

			bs.addLog("info", fmt.Sprintf("[Langkah %d] TEMPATKAN pos %d (%d,%d): %s (%s) - VALID",
				bs.stepCount, pos, row, col, student.Name, student.Kelas))

			// REKURSI: lanjut ke kursi berikutnya
			if bs.solve(pos + 1) {
				return true
			}

			// BACKTRACK: batalkan penempatan karena tidak ada solusi lanjutan
			bs.seats[pos] = nil
			bs.used[i] = false
			bs.backtrackCount++

			bs.addLog("warning", fmt.Sprintf("[Langkah %d] BACKTRACK pos %d (%d,%d): BATAL %s (%s) - Alasan: tidak ada solusi valid untuk posisi selanjutnya",
				bs.stepCount, pos, row, col, student.Name, student.Kelas))
		} else {
			// TIDAK VALID: langsung skip, log alasannya
			bs.addLog("error", fmt.Sprintf("[Langkah %d] TOLAK pos %d (%d,%d): %s (%s) - %s",
				bs.stepCount, pos, row, col, student.Name, student.Kelas, reason))
		}
	}

	// Tidak ada mahasiswa yang cocok untuk posisi ini
	bs.addLog("error", fmt.Sprintf("[Langkah %d] DEADEND pos %d (%d,%d): tidak ada mahasiswa yang valid untuk posisi ini",
		bs.stepCount, pos, row, col))
	return false
}

// isValidPosition - cek apakah posisi valid untuk kelas tertentu
// Aturan: tidak boleh ada tetangga (kiri, atas) dengan kelas yang sama
// Kanan dan bawah tidak dicek karena belum diisi
// Return: (valid, alasan) - alasan berisi penjelasan jika tidak valid
func (bs *BacktrackingSolver) isValidPosition(pos int, kelas string) (bool, string) {
	row := pos / bs.cols
	col := pos % bs.cols

	// Cek tetangga kiri
	if col > 0 {
		leftIndex := row*bs.cols + (col - 1)
		leftSeat := bs.seats[leftIndex]
		if leftSeat != nil && leftSeat.Kelas == kelas {
			return false, fmt.Sprintf("KONFLIK KIRI: tetangga kiri [%s (%s)] memiliki kelas yang sama",
				leftSeat.Name, leftSeat.Kelas)
		}
	}

	// Cek tetangga atas
	if row > 0 {
		topIndex := (row-1)*bs.cols + col
		topSeat := bs.seats[topIndex]
		if topSeat != nil && topSeat.Kelas == kelas {
			return false, fmt.Sprintf("KONFLIK ATAS: tetangga atas [%s (%s)] memiliki kelas yang sama",
				topSeat.Name, topSeat.Kelas)
		}
	}

	return true, "OK"
}

// buildSeatsResult - konversi hasil ke format response
func (bs *BacktrackingSolver) buildSeatsResult() []SeatResult {
	results := make([]SeatResult, len(bs.seats))

	for i, student := range bs.seats {
		row := i/bs.cols + 1
		col := i%bs.cols + 1

		results[i] = SeatResult{
			Position: i,
			Row:      row,
			Col:      col,
			Student:  student,
		}
	}

	return results
}

// validateSeatingArrangement - validasi susunan kursi yang sudah ada
// Mengecek semua 4 tetangga (atas, bawah, kiri, kanan)
func validateSeatingArrangement(seats []SeatResult, rows, cols int) (bool, []Conflict) {
	conflicts := make([]Conflict, 0)

	for _, seat := range seats {
		if seat.Student == nil {
			continue
		}

		pos := seat.Position
		row := pos / cols
		col := pos % cols
		kelas := seat.Student.Kelas

		// Cek 4 tetangga
		neighbors := [][2]int{
			{row - 1, col}, // atas
			{row + 1, col}, // bawah
			{row, col - 1}, // kiri
			{row, col + 1}, // kanan
		}

		for _, neighbor := range neighbors {
			nr, nc := neighbor[0], neighbor[1]

			if nr >= 0 && nr < rows && nc >= 0 && nc < cols {
				neighborIndex := nr*cols + nc

				for _, neighborSeat := range seats {
					if neighborSeat.Position == neighborIndex && neighborSeat.Student != nil {
						if neighborSeat.Student.Kelas == kelas {
							// Cek duplikat konflik
							duplicate := false
							for _, c := range conflicts {
								if (c.Position1 == pos && c.Position2 == neighborIndex) ||
									(c.Position1 == neighborIndex && c.Position2 == pos) {
									duplicate = true
									break
								}
							}

							if !duplicate {
								conflicts = append(conflicts, Conflict{
									Position1: pos,
									Position2: neighborIndex,
									Class:     kelas,
									Message: fmt.Sprintf("Konflik: Posisi %d dan %d kelas sama (%s)",
										pos, neighborIndex, kelas),
								})
							}
						}
						break
					}
				}
			}
		}
	}

	return len(conflicts) == 0, conflicts
}
