// public/js/app.js

const API_BASE_URL = '/api';

// --- Fungsi Umum ---

function saveUserToSession(user) {
    localStorage.setItem('currentUser', JSON.stringify(user));
}

function getCurrentUser() {
    const user = localStorage.getItem('currentUser');
    return user ? JSON.parse(user) : null;
}

function logout() {
    localStorage.removeItem('currentUser');
    window.location.href = '/';
}

// --- Halaman Login ---

document.addEventListener('DOMContentLoaded', () => {
    const loginForm = document.getElementById('loginForm');
    if (loginForm) {
        loginForm.addEventListener('submit', handleLogin);
        
        // Cek jika sudah login, alihkan
        const user = getCurrentUser();
        if (user) {
            redirectToDashboard(user.role);
        }
    }
});

function redirectToDashboard(role) {
    if (role === 'admin') {
        window.location.href = '/admin';
    } else if (role === 'patient') {
        // ID Pasien digunakan sebagai bagian dari URL, 
        // di aplikasi nyata harusnya hanya /patient
        const user = getCurrentUser(); 
        if(user) {
            window.location.href = '/patient?id=' + user.id; 
        } else {
             window.location.href = '/patient'; 
        }
    }
}

async function handleLogin(event) {
    event.preventDefault();
    const username = document.getElementById('username').value;
    const uid = document.getElementById('uid').value; // <--- BARU: Ambil UID
    const messageElement = document.getElementById('message');

    try {
        const response = await fetch(`${API_BASE_URL}/login`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            // Kirim Username dan UID
            body: JSON.stringify({ username, uid }) 
        });

        const data = await response.json();

        if (response.ok) {
            messageElement.textContent = data.message;
            saveUserToSession(data.user);
            redirectToDashboard(data.user.role);
        } else {
            messageElement.textContent = `Login Gagal: ${data.error}`;
        }
    } catch (error) {
        messageElement.textContent = 'Terjadi kesalahan jaringan.';
    }
}


// --- Halaman Admin ---

function initAdminPage() {
    const user = getCurrentUser();
    if (!user || user.role !== 'admin') {
        logout(); // Paksa keluar jika bukan admin
        return;
    }

    document.getElementById('adminUsername').textContent = user.username;

    // Tambahkan listener form
    document.getElementById('createPatientForm').addEventListener('submit', handleCreatePatient);
    document.getElementById('createScheduleForm').addEventListener('submit', handleCreateSchedule);

    fetchPatients(); // Muat data pasien saat halaman dimuat
}

async function fetchPatients() {
    try {
        const response = await fetch(`${API_BASE_URL}/admin/patients`);
        const patients = await response.json();
        
        const patientListUl = document.getElementById('patientList');
        const selectPatientId = document.getElementById('schedulePatientId');
        const viewSchedulePatientId = document.getElementById('viewSchedulePatientId');
        
        patientListUl.innerHTML = '';
        selectPatientId.innerHTML = '<option value="">Pilih Pasien</option>';
        viewSchedulePatientId.innerHTML = '<option value="">Pilih Pasien untuk Dilihat</option>';

        patients.forEach(patient => {
            // Daftar Pasien
            const li = document.createElement('li');
            li.textContent = `${patient.username} (UID: ${patient.uid})`; // Tampilkan UID
            patientListUl.appendChild(li);

            // Dropdown Jadwal
            const option = document.createElement('option');
            option.value = patient.uid; // Gunakan UID
            option.textContent = `${patient.username} (UID: ${patient.uid})`;
            
            selectPatientId.appendChild(option.cloneNode(true));
            viewSchedulePatientId.appendChild(option.cloneNode(true));
        });
    } catch (error) {
        console.error('Gagal memuat pasien:', error);
    }
}

async function handleCreatePatient(event) {
    event.preventDefault();
    const username = document.getElementById('newPatientUsername').value;
    // PASTIKAN ID ELEMEN DI SINI SAMA DENGAN ID DI HTML
    const uid = document.getElementById('newPatientUID').value; 

    // Cek Debug: Pastikan nilai UID tidak kosong sebelum mengirim
    console.log("Mengirim Username:", username, "UID:", uid); 

    if (!uid) {
         alert("UID tidak boleh kosong!");
         return; // Hentikan proses jika kosong
    }

    try {
        const response = await fetch(`${API_BASE_URL}/admin/patient`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            // KUNCI JSON HARUS 'username' dan 'uid'
            body: JSON.stringify({ username, uid }) 
        });

        const data = await response.json();

        if (response.ok) {
            alert(`Pasien ${data.user.username} berhasil dibuat!`);
            fetchPatients(); // Muat ulang daftar
            document.getElementById('createPatientForm').reset();
        } else {
            alert(`Gagal membuat pasien: ${data.error}`);
        }
    } catch (error) {
        console.error('Gagal membuat pasien:', error);
    }
}

async function handleCreateSchedule(event) {
    event.preventDefault();
    
    const patient_uid = document.getElementById('schedulePatientId').value;
    const medication = document.getElementById('scheduleMedication').value; // Ambil nilai
    const dosage = document.getElementById('scheduleDosage').value;         // Ambil nilai
    const scheduled_time = document.getElementById('scheduledTime').value;   // Ambil nilai (sesuai ID HTML)

    // DEBUG: Cek nilai sebelum dikirim
    console.log("Data Kirim Jadwal:", { patient_uid, medication, dosage, scheduled_time });
    
    if (!patient_uid || !medication || !scheduled_time) {
        alert("Pilih Pasien, Nama Obat, dan Waktu terlebih dahulu.");
        return;
    }

    try {
        const response = await fetch(`${API_BASE_URL}/admin/schedule`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            // Kirim sesuai kunci JSON yang diharapkan controller Golang
            body: JSON.stringify({ patient_uid, medication, dosage, scheduled_time }) 
        });

        const data = await response.json();

        if (response.ok) {
            alert("Jadwal berhasil dibuat!");
            // Refresh tabel jadwal untuk pasien yang dipilih
            fetchSchedules(patient_uid); 
            document.getElementById('createScheduleForm').reset();
        } else {
            // Tampilkan detail error dari backend Golang
            console.error('Error dari API:', data);
            alert(`Gagal membuat jadwal: ${data.error}. Detail: ${data.details || 'Tidak ada detail.'}`);
        }
    } catch (error) {
        console.error('Terjadi kesalahan jaringan/parsing:', error);
        alert('Terjadi kesalahan jaringan. Cek Console (F12) untuk detail.');
    }
}

async function fetchSchedules(patientId) {
    const scheduleListUl = document.getElementById('scheduleList');
    const messageElement = document.getElementById('scheduleMessage'); 

    scheduleListUl.innerHTML = '<li>Memuat jadwal...</li>'; // Tambahkan indikator loading
    if (!patientId) {
        scheduleListUl.innerHTML = '';
        if (messageElement) messageElement.textContent = '';
        return;
    }

    try {
        const response = await fetch(`${API_BASE_URL}/admin/schedules/${patientId}`); 
        
        if (!response.ok) {
            const errorData = await response.json();
            const errorMessage = `Gagal memuat jadwal (Status: ${response.status}). Detail: ${errorData.error || 'Server error'}`;
            console.error('API Error:', errorData);
            scheduleListUl.innerHTML = `<li>${errorMessage}</li>`;
            return;
        }

        const schedules = await response.json(); 

        scheduleListUl.innerHTML = '';

        if (schedules.length === 0) {
            scheduleListUl.innerHTML = '<li>Tidak ada jadwal untuk pasien ini.</li>';
            return;
        }
        
        if (messageElement) messageElement.textContent = ''; 

        schedules.forEach(schedule => {
            const li = document.createElement('li');
            const takenClass = schedule.is_taken ? 'taken' : '';
            const status = schedule.is_taken ? 'Sudah Diminum' : 'Belum Diminum';
            
            li.className = takenClass;

            // Pastikan MedicineName, Dosage, dan Time sesuai dengan JSON dari backend
            li.innerHTML = `
                <strong>${schedule.MedicineName}</strong> - ${schedule.Dosage} <br>
                Waktu: ${new Date(schedule.Time).toLocaleString()} <br>
                Status: ${status}
            `;
            scheduleListUl.appendChild(li);
        });

    } catch (error) {
        console.error('Gagal memuat jadwal (Network/Parsing):', error);
        
        scheduleListUl.innerHTML = '<li>Error jaringan saat memuat jadwal. (Cek Console)</li>';
        if (messageElement) {
             messageElement.textContent = 'Gagal memuat jadwal obat. (Cek Console)';
        }
    }
}


// --- Halaman Pasien ---

function initPatientPage() {
    const user = getCurrentUser();
    if (!user || user.role !== 'patient') {
        logout(); // Paksa keluar jika bukan pasien
        return;
    }

    document.getElementById('patientUsername').textContent = user.username;
    fetchMySchedules(user.uid); // Panggil dengan UID
}

async function fetchMySchedules(patientId) {
    const scheduleListUl = document.getElementById('myScheduleList');
    const messageElement = document.getElementById('scheduleMessage');
    scheduleListUl.innerHTML = '';
    messageElement.textContent = 'Memuat jadwal...';

    try {
        // Panggil API menggunakan UID pasien
        const response = await fetch(`${API_BASE_URL}/patient/schedules/${patientId}`);
        
        // Cek status respons sebelum mencoba parsing JSON
        if (!response.ok) {
            const errorData = await response.json();
            messageElement.textContent = `Gagal memuat jadwal: ${errorData.error || 'Server error'}`;
            console.error('API Error:', errorData);
            return;
        }
        
        const schedules = await response.json();

        if (schedules.length === 0) {
            messageElement.textContent = 'Anda belum memiliki jadwal obat.';
            return;
        }
        
        messageElement.textContent = ''; // Hapus pesan 'Memuat' jika berhasil

        schedules.forEach(schedule => {
            const li = document.createElement('li');
            const takenClass = schedule.is_taken ? 'taken' : '';
            const status = schedule.is_taken ? 'Sudah Diminum' : 'Belum Diminum';
            
            li.className = takenClass;
            
            // 🚨 PERBAIKAN: Gunakan MedicineName dan Time
            li.innerHTML = `
                <strong>${schedule.MedicineName}</strong> - ${schedule.Dosage} <br>
                Waktu: ${new Date(schedule.Time).toLocaleString()} <br> 
                Status: ${status}
            `;

            if (!schedule.is_taken) {
                const button = document.createElement('button');
                button.textContent = 'Tandai Sudah Diminum';
                button.onclick = () => markAsTaken(schedule.ID, patientId); 
                li.appendChild(button);
            }
            
            scheduleListUl.appendChild(li);
        });

    } catch (error) {
        console.error('Gagal memuat jadwal (Network/Parsing):', error);
        messageElement.textContent = 'Gagal memuat jadwal obat. (Cek Console)';
    }
}

async function markAsTaken(scheduleId, patientId) {
    try {
        const response = await fetch(`${API_BASE_URL}/patient/schedule/taken/${scheduleId}`, {
            method: 'PUT'
        });

        if (response.ok) {
            alert('Jadwal berhasil diperbarui!');
            fetchMySchedules(patientId); // Muat ulang jadwal
        } else {
            const data = await response.json();
            alert(`Gagal memperbarui jadwal: ${data.error}`);
        }
    } catch (error) {
        console.error('Gagal memperbarui jadwal:', error);
    }
}