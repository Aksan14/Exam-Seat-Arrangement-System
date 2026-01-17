
const API_URL = 'http://localhost:8080/api';

// Data global
let students = [];       // daftar mahasiswa
let currentSeats = [];   // hasil penyusunan
let rows = 3;            // baris ruangan
let cols = 4;            // kolom ruangan
let classColors = {};    // warna per kelas
let colorIndex = 0;      // counter warna

// Daftar warna untuk kelas
const COLORS = [
    'color-1', 'color-2', 'color-3', 'color-4', 'color-5',
    'color-6', 'color-7', 'color-8', 'color-9', 'color-10'
];

// inisialisasi event listeners
document.addEventListener('DOMContentLoaded', () => {
    document.getElementById('rows').addEventListener('input', updateCapacity);
    document.getElementById('cols').addEventListener('input', updateCapacity);
    
    // Event listener untuk tombol (hindari onclick inline yang bisa double trigger)
    document.getElementById('btnAddClass').addEventListener('click', addClassStudents);
    document.getElementById('btnAddStudent').addEventListener('click', addStudent);
    
    updateCapacity();
    checkServer();
});

// Cek koneksi ke backend
async function checkServer() {
    const el = document.getElementById('serverStatus');
    const text = el.querySelector('.status-text');
    
    try {
        const res = await fetch(`${API_URL}/health`);
        if (res.ok) {
            el.className = 'server-status connected';
            text.textContent = 'Server OK';
        } else {
            throw new Error();
        }
    } catch {
        el.className = 'server-status disconnected';
        text.textContent = 'Server tidak terhubung';
    }
}

// Update kapasitas ruangan
function updateCapacity() {
    rows = parseInt(document.getElementById('rows').value) || 1;
    cols = parseInt(document.getElementById('cols').value) || 1;
    document.getElementById('capacity').textContent = rows * cols;
}

// Tambah kelas baru (tanpa mahasiswa)
function addClassStudents() {
    const className = document.getElementById('className').value.trim();
    
    if (!className) {
        alert('Masukkan nama kelas');
        return;
    }
    
    // Cek apakah kelas sudah ada
    if (classColors[className]) {
        alert('Kelas sudah ada');
        return;
    }
    
    // Tambah kelas dengan warna
    classColors[className] = COLORS[colorIndex % COLORS.length];
    colorIndex++;
    
    document.getElementById('className').value = '';
    updateClassList();
    updateClassDropdown();
}

// Update tampilan daftar kelas
function updateClassList() {
    const container = document.getElementById('classList');
    const classes = Object.keys(classColors);
    
    if (classes.length === 0) {
        container.innerHTML = '<span class="empty-msg-inline">Belum ada kelas</span>';
        return;
    }
    
    container.innerHTML = classes.map(k => `
        <span class="class-tag-item ${classColors[k]}">${k} <button onclick="removeClass('${k}')">&times;</button></span>
    `).join('');
}

// Hapus kelas
function removeClass(className) {
    if (confirm(`Hapus kelas ${className} dan semua mahasiswanya?`)) {
        // Hapus mahasiswa dari kelas ini
        students = students.filter(s => s.kelas !== className);
        // Hapus kelas dari daftar warna
        delete classColors[className];
        
        updateClassList();
        updateClassDropdown();
        updateStudentList();
    }
}

// Tambah satu mahasiswa manual
function addStudent() {
    const name = document.getElementById('studentName').value.trim();
    const kelas = document.getElementById('studentClass').value;
    
    if (!name) {
        alert('Masukkan nama mahasiswa');
        return;
    }
    if (!kelas) {
        alert('Pilih kelas terlebih dahulu. Tambah kelas dulu jika belum ada.');
        return;
    }
    
    students.push({ name, kelas });
    
    document.getElementById('studentName').value = '';
    updateStudentList();
}

// Update dropdown kelas berdasarkan kelas yang sudah ada
function updateClassDropdown() {
    const select = document.getElementById('studentClass');
    const classes = Object.keys(classColors);
    
    select.innerHTML = '<option value="">-- Pilih Kelas --</option>';
    classes.forEach(k => {
        select.innerHTML += `<option value="${k}">${k}</option>`;
    });
}

// Hapus satu mahasiswa
function removeStudent(index) {
    students.splice(index, 1);
    updateStudentList();
}

// Hapus semua mahasiswa
function clearAllStudents() {
    if (Object.keys(classColors).length === 0 && students.length === 0) return;
    if (confirm('Hapus semua kelas dan mahasiswa?')) {
        students = [];
        classColors = {};
        colorIndex = 0;
        updateClassList();
        updateStudentList();
        updateClassDropdown();
    }
}

// Muat data contoh
function loadSampleData() {
    students = [];
    classColors = {};
    colorIndex = 0;
    
    // Data contoh: 3 kelas x 4 mahasiswa
    const sample = [
        { name: 'A1', kelas: 'IF-A' }, { name: 'A2', kelas: 'IF-A' },
        { name: 'A3', kelas: 'IF-A' }, { name: 'A4', kelas: 'IF-A' },
        { name: 'B1', kelas: 'IF-B' }, { name: 'B2', kelas: 'IF-B' },
        { name: 'B3', kelas: 'IF-B' }, { name: 'B4', kelas: 'IF-B' },
        { name: 'C1', kelas: 'IF-C' }, { name: 'C2', kelas: 'IF-C' },
        { name: 'C3', kelas: 'IF-C' }, { name: 'C4', kelas: 'IF-C' }
    ];
    
    students = sample;
    
    ['IF-A', 'IF-B', 'IF-C'].forEach(k => {
        classColors[k] = COLORS[colorIndex % COLORS.length];
        colorIndex++;
    });
    
    document.getElementById('rows').value = 3;
    document.getElementById('cols').value = 4;
    updateCapacity();
    updateClassList();
    updateStudentList();
    updateClassDropdown();
    
    alert('Data contoh dimuat:\n- IF-A: 4 mahasiswa\n- IF-B: 4 mahasiswa\n- IF-C: 4 mahasiswa\n- Ruangan: 3x4');
}

// Update tampilan daftar mahasiswa
function updateStudentList() {
    const list = document.getElementById('studentList');
    const total = document.getElementById('totalStudents');
    const summary = document.getElementById('classSummary');
    
    total.textContent = students.length;
    
    // Hitung per kelas
    const counts = {};
    students.forEach(s => counts[s.kelas] = (counts[s.kelas] || 0) + 1);
    
    summary.innerHTML = Object.entries(counts)
        .map(([k, v]) => `<span class="class-badge ${classColors[k]}">${k}: ${v}</span>`)
        .join('');
    
    if (students.length === 0) {
        list.innerHTML = '<p class="empty-msg">Belum ada data</p>';
        return;
    }
    
    list.innerHTML = students.map((s, i) => `
        <div class="student-item">
            <span class="name">${s.name}</span>
            <span class="class-tag ${classColors[s.kelas]}">${s.kelas}</span>
            <button class="remove-btn" onclick="removeStudent(${i})">×</button>
        </div>
    `).join('');
}

// ============================================
// GENERATE DENAH (PANGGIL API)
// ============================================

async function generateSeating() {
    rows = parseInt(document.getElementById('rows').value) || 1;
    cols = parseInt(document.getElementById('cols').value) || 1;
    const total = rows * cols;
    
    if (students.length === 0) {
        showStatus('error', 'Belum ada data mahasiswa');
        return;
    }
    
    if (students.length !== total) {
        showStatus('warning', `Jumlah mahasiswa (${students.length}) tidak sama dengan kapasitas (${total})`);
        return;
    }
    
    showLoading(true);
    
    try {
        const res = await fetch(`${API_URL}/generate`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ students, rows, cols })
        });
        
        const data = await res.json();
        
        if (data.success) {
            currentSeats = data.seats;
            showStatus('success', data.message);
            showStats(data.stats);
            renderGrid(data.seats);
            renderLegend();
            renderLog(data.logs);
        } else {
            showStatus('error', data.message);
            renderLog(data.logs);
        }
    } catch (err) {
        showStatus('error', 'Gagal terhubung ke server. Pastikan backend sudah jalan.');
        checkServer();
    } finally {
        showLoading(false);
    }
}

// ============================================
// RENDER TAMPILAN
// ============================================

function showLoading(show) {
    document.getElementById('loadingOverlay').classList.toggle('active', show);
}

function showStatus(type, msg) {
    const el = document.getElementById('statusMessage');
    el.className = `status-message ${type}`;
    el.textContent = msg;
}

function showStats(stats) {
    document.getElementById('algorithmStats').innerHTML = `
        <div class="stat-item">
            <div class="value">${stats.totalSteps}</div>
            <div class="label">Langkah</div>
        </div>
        <div class="stat-item">
            <div class="value">${stats.backtrackCount}</div>
            <div class="label">Backtrack</div>
        </div>
        <div class="stat-item">
            <div class="value">${stats.executionTime.toFixed(2)}ms</div>
            <div class="label">Waktu</div>
        </div>
        <div class="stat-item">
            <div class="value">${stats.rows}x${stats.cols}</div>
            <div class="label">Ukuran</div>
        </div>
    `;
}

function renderGrid(seats) {
    const grid = document.getElementById('seatingGrid');
    grid.style.gridTemplateColumns = `repeat(${cols}, 85px)`;
    
    grid.innerHTML = seats.map((seat, i) => {
        if (seat.student) {
            return `
                <div class="seat ${classColors[seat.student.kelas]}" title="${seat.student.name} (${seat.student.kelas})">
                    <span class="seat-number">${seat.row}-${seat.col}</span>
                    <span class="student-name">${seat.student.name}</span>
                    <span class="class-name">${seat.student.kelas}</span>
                </div>
            `;
        }
        return `
            <div class="seat empty">
                <span class="seat-number">${seat.row}-${seat.col}</span>
                <span class="student-name">-</span>
            </div>
        `;
    }).join('');
}

function renderLegend() {
    const classes = [...new Set(students.map(s => s.kelas))];
    document.getElementById('legend').innerHTML = classes.map(k => `
        <div class="legend-item">
            <div class="legend-color ${classColors[k]}"></div>
            <span>${k}</span>
        </div>
    `).join('');
}

function renderLog(logs) {
    const el = document.getElementById('processLog');
    if (!logs || logs.length === 0) {
        el.innerHTML = '<p class="empty-msg">Log akan muncul di sini</p>';
        return;
    }
    el.innerHTML = logs.map(l => `<div class="log-entry ${l.type}">${l.message}</div>`).join('');
    el.scrollTop = el.scrollHeight;
}

// ============================================
// EXPORT
// ============================================

function exportToPDF() {
    if (currentSeats.length === 0) {
        alert('Generate denah dulu');
        return;
    }
    
    const win = window.open('', '_blank');
    win.document.write(`
        <!DOCTYPE html>
        <html>
        <head>
            <title>Denah Tempat Duduk</title>
            <style>
                body { font-family: Arial, sans-serif; padding: 20px; }
                h1 { text-align: center; }
                table { border-collapse: collapse; margin: 20px auto; }
                td { border: 1px solid #333; padding: 12px 16px; text-align: center; min-width: 70px; }
                .a { background: #dbeafe; }
                .b { background: #f3e8ff; }
                .c { background: #d1fae5; }
                .d { background: #fef3c7; }
            </style>
        </head>
        <body>
            ${generateExportHTML()}
            <script>window.print();</script>
        </body>
        </html>
    `);
    win.document.close();
}

function exportToExcel() {
    if (currentSeats.length === 0) {
        alert('Generate denah dulu');
        return;
    }
    
    let csv = 'Denah Tempat Duduk Ujian\n\n';
    csv += `Ruangan: ${rows} x ${cols}\n\n`;
    
    for (let r = 0; r < rows; r++) {
        let row = [];
        for (let c = 0; c < cols; c++) {
            const seat = currentSeats[r * cols + c];
            row.push(seat.student ? `${seat.student.name}(${seat.student.kelas})` : '-');
        }
        csv += row.join(',') + '\n';
    }
    
    const blob = new Blob([csv], { type: 'text/csv;charset=utf-8;' });
    const link = document.createElement('a');
    link.href = URL.createObjectURL(blob);
    link.download = 'denah_kursi.csv';
    link.click();
}

function printSeating() {
    if (currentSeats.length === 0) {
        alert('Generate denah dulu');
        return;
    }
    window.print();
}

function generateExportHTML() {
    const classes = [...new Set(students.map(s => s.kelas))];
    const date = new Date().toLocaleDateString('id-ID', { 
        weekday: 'long', year: 'numeric', month: 'long', day: 'numeric' 
    });
    
    let html = `
        <h1>DENAH TEMPAT DUDUK UJIAN</h1>
        <p style="text-align:center">Tanggal: ${date}</p>
        <p style="text-align:center">Ruangan: ${rows} x ${cols} | Peserta: ${students.length}</p>
        <p style="text-align:center;margin-bottom:10px"><strong>PAPAN TULIS</strong></p>
        <table>
    `;
    
    for (let r = 0; r < rows; r++) {
        html += '<tr>';
        for (let c = 0; c < cols; c++) {
            const seat = currentSeats[r * cols + c];
            if (seat.student) {
                const cls = ['a','b','c','d'][classes.indexOf(seat.student.kelas) % 4];
                html += `<td class="${cls}"><strong>${seat.student.name}</strong><br><small>${seat.student.kelas}</small></td>`;
            } else {
                html += '<td>-</td>';
            }
        }
        html += '</tr>';
    }
    
    html += '</table>';
    return html;
}

// Debug
window.debug = { students: () => students, seats: () => currentSeats };
