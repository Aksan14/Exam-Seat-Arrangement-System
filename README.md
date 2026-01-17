# Sistem Penyusunan Tempat Duduk Ujian

Implementasi algoritma backtracking untuk menyusun denah tempat duduk ujian dengan aturan mahasiswa sekelas tidak boleh bersebelahan.

## Struktur Project

```
DSA-2026/
├── backend/                 
│   ├── main.go             # Server HTTP dan routing
│   ├── models.go           # Struktur data
│   ├── backtracking.go     # Algoritma backtracking
│   └── go.mod              
│
└── frontend/               
    ├── index.html          
    ├── style.css           
    └── script.js           
```

## Cara Menjalankan

### 1. Jalankan Backend

```bash
cd backend
go run .
```

Server berjalan di `http://localhost:8080`

### 2. Buka Browser

Akses `http://localhost:8080`

## API

| Method | Endpoint | Fungsi |
|--------|----------|--------|
| GET | /api/health | Cek status server |
| POST | /api/generate | Generate denah kursi |
| POST | /api/validate | Validasi susunan |

### Request /api/generate

```json
{
    "students": [
        {"name": "A1", "kelas": "IF-A"},
        {"name": "B1", "kelas": "IF-B"}
    ],
    "rows": 3,
    "cols": 4
}
```

### Response

```json
{
    "success": true,
    "message": "Berhasil",
    "seats": [...],
    "logs": [...],
    "stats": {
        "totalSteps": 25,
        "backtrackCount": 3,
        "executionTime": 0.5
    }
}
```

## Algoritma

### Pseudocode Backtracking

```
fungsi solve(posisi):
    jika posisi == totalKursi:
        return true  // selesai
    
    untuk setiap mahasiswa:
        jika belum dipakai:
            jika posisiValid(posisi, mahasiswa.kelas):
                tempatkan mahasiswa di posisi
                tandai sudah dipakai
                
                jika solve(posisi + 1):
                    return true
                
                // backtrack
                kosongkan posisi
                tandai belum dipakai
    
    return false  // tidak ada solusi
```

### Validasi Posisi

Posisi valid jika tetangga kiri dan atas tidak memiliki kelas yang sama. Tetangga kanan dan bawah tidak perlu dicek karena belum diisi.

## Contoh

Input:
- Mahasiswa: A1-A4 (IF-A), B1-B4 (IF-B), C1-C4 (IF-C)
- Ruangan: 3 x 4

Output:
```
┌────┬────┬────┬────┐
│ A1 │ B1 │ C1 │ A2 │
├────┼────┼────┼────┤
│ B2 │ C2 │ A3 │ B3 │
├────┼────┼────┼────┤
│ C3 │ A4 │ B4 │ C4 │
└────┴────┴────┴────┘
```

Tidak ada mahasiswa sekelas yang bersebelahan.
