/**
 * Portal LION CMS v2.4 • BPK RI Perwakilan Provinsi Lampung
 * Client-side Controller & API Integration
 */

// Global State
let currentUser = null;
let currentEditingBookId = null;
let currentBookingStatus = 'all';
let currentBookCategory = 'all';

// Inisialisasi saat DOM selesai dimuat
document.addEventListener('DOMContentLoaded', () => {
  checkAuthSession();
});

// 1. Pemeriksaan Sesi Autentikasi Pengguna
async function checkAuthSession() {
  try {
    const res = await fetch('/api/v1/auth/me', {
      headers: { 'Accept': 'application/json' },
    });

    if (res.ok) {
      const data = await res.json();
      if (data.status === 'success' && (data.data.role === 'admin' || data.data.role === 'librarian')) {
        currentUser = data.data;
        updateUserProfileHeader(currentUser);
        showAppShell();
        loadInitialData();
        return;
      }
    }
    showLoginScreen();
  } catch (err) {
    console.warn('Gagal memverifikasi sesi, menampilkan layar login:', err);
    showLoginScreen();
  }
}

function updateUserProfileHeader(user) {
  const nameEl = document.getElementById('headerAdminName');
  const nipEl = document.getElementById('headerAdminNip');
  if (nameEl) nameEl.textContent = user.name || 'Pustakawan Admin';
  if (nipEl) nipEl.textContent = 'NIP. ' + (user.nip_ktp || '19880412 201101 1 003');
}

function showLoginScreen() {
  const login = document.getElementById('login-screen');
  const app = document.getElementById('app-shell');
  if (login) {
    login.classList.remove('hidden');
    login.classList.add('flex');
  }
  if (app) app.classList.add('hidden');
}

function showAppShell() {
  const login = document.getElementById('login-screen');
  const app = document.getElementById('app-shell');
  if (login) {
    login.classList.add('hidden');
    login.classList.remove('flex');
  }
  if (app) app.classList.remove('hidden');
}

// 2. Handler Autentikasi (Login, Logout, Ganti Password)
async function handleLogin() {
  const usernameInput = document.getElementById('usernameInput');
  const passwordInput = document.getElementById('passwordInput');
  const submitBtn = document.getElementById('loginSubmitBtn');

  if (!usernameInput || !passwordInput) return;

  const identity = usernameInput.value.trim();
  const password = passwordInput.value;

  if (!identity || !password) {
    showToast('Mohon isi Username/NIP dan Kata Sandi.', 'error');
    return;
  }

  const origText = submitBtn ? submitBtn.innerHTML : '';
  if (submitBtn) {
    submitBtn.disabled = true;
    submitBtn.innerHTML = `
      <svg class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" fill="none" viewBox="0 0 24 24">
        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
        <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
      </svg> Memverifikasi...
    `;
  }

  try {
    const res = await fetch('/api/v1/auth/login', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ identity, password }),
    });

    const result = await res.json();

    if (res.ok && result.status === 'success') {
      currentUser = result.user;
      updateUserProfileHeader(currentUser);
      showAppShell();
      navigateTo('dashboard');
      loadInitialData();
      showToast(result.message || 'Selamat datang kembali, Pustakawan Admin.');
    } else {
      showToast(result.message || 'Kredensial tidak valid.', 'error');
    }
  } catch (err) {
    showToast('Gagal terhubung ke server backend.', 'error');
  } finally {
    if (submitBtn) {
      submitBtn.disabled = false;
      submitBtn.innerHTML = origText;
    }
  }
}

async function logoutSystem() {
  try {
    await fetch('/api/v1/auth/logout', { method: 'POST' });
  } catch (err) {
    console.error('Logout error:', err);
  }
  currentUser = null;
  showLoginScreen();
  showToast('Sesi kerja admin telah diakhiri secara aman.');
}

async function submitChangePassword(form) {
  const oldPassword = form.old_password.value;
  const newPassword = form.new_password.value;

  if (newPassword.length < 6) {
    showToast('Kata sandi baru minimal 6 karakter.', 'error');
    return;
  }

  try {
    const res = await fetch('/api/v1/auth/change-password', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ old_password: oldPassword, new_password: newPassword }),
    });

    const result = await res.json();
    if (res.ok && result.status === 'success') {
      form.reset();
      toggleModal('passwordModal', false);
      showToast('Kata sandi kedinasan berhasil diperbarui.');
    } else {
      showToast(result.message || 'Gagal mengubah kata sandi.', 'error');
    }
  } catch (err) {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

// 3. SPA Navigasi Antar Halaman
function navigateTo(route) {
  document.querySelectorAll('.view-section').forEach(sec => sec.classList.add('hidden'));
  const target = document.getElementById('view-' + route);
  if (target) target.classList.remove('hidden');

  // Update Sidebar Nav Status
  document.querySelectorAll('#sidebar-nav .nav-item').forEach(btn => {
    if (btn.dataset.route === route) {
      btn.classList.add('bg-primary', 'text-on-primary', 'font-semibold', 'shadow-sm');
      btn.classList.remove('text-on-surface-variant', 'hover:bg-surface-container-high');
    } else {
      btn.classList.remove('bg-primary', 'text-on-primary', 'font-semibold', 'shadow-sm');
      btn.classList.add('text-on-surface-variant', 'hover:bg-surface-container-high');
    }
  });

  // Update Horizontal Tabs Status
  document.querySelectorAll('#horizontal-tabs .tab-item').forEach(tab => {
    if (tab.dataset.route === route) {
      tab.classList.add('border-[#800000]', 'text-[#800000]', 'font-semibold');
      tab.classList.remove('border-transparent', 'text-gray-600');
    } else {
      tab.classList.remove('border-[#800000]', 'text-[#800000]', 'font-semibold');
      tab.classList.add('border-transparent', 'text-gray-600');
    }
  });

  const searchInput = document.getElementById('globalSearch');
  if (searchInput) {
    searchInput.value = '';
    filterCurrentTable('');
  }

  // Hook pemicu pengambilan data spesifik halaman
  if (route === 'dashboard') {
    fetchDashboardMetrics();
  } else if (route === 'daftar-hadir') {
    fetchAttendances();
  } else if (route === 'booking-buku') {
    fetchBookings(currentBookingStatus);
  } else if (route === 'jadwal-kunjungan') {
    fetchVisits();
  } else if (route === 'katalog-buku') {
    fetchBooks(currentBookCategory);
  } else if (route === 'koleksi-pdf') {
    fetchDigitalCollections();
  } else if (route === 'survey-kepuasan') {
    fetchSurveys();
  } else if (route === 'pusat-laporan') {
    fetchArchives();
  }

  window.scrollTo({ top: 0, behavior: 'smooth' });
}

function loadInitialData() {
  fetchDashboardMetrics();
  fetchAttendances();
  fetchBookings('all');
  fetchVisits();
  fetchBooks('all');
  fetchDigitalCollections();
  fetchSurveys();
  fetchArchives();
}

// 4. Modul Dashboard: Metrik Real-Time
async function fetchDashboardMetrics() {
  try {
    const res = await fetch('/api/v1/dashboard/metrics');
    if (!res.ok) return;

    const json = await res.json();
    if (json.status !== 'success') return;

    const data = json.data;

    const activeBorrowsEl = document.getElementById('dash-active-borrows');
    const overdueCountEl = document.getElementById('dash-overdue-count');
    const faceAttEl = document.getElementById('dash-face-att-count');
    const manualAttEl = document.getElementById('dash-manual-att-count');
    const ikpScoreEl = document.getElementById('dash-ikp-score');

    if (activeBorrowsEl) activeBorrowsEl.textContent = data.active_borrows;
    if (overdueCountEl) overdueCountEl.textContent = data.overdue_count;
    if (faceAttEl) faceAttEl.textContent = data.face_attendance_count;
    if (manualAttEl) manualAttEl.textContent = data.manual_attendance_count;
    if (ikpScoreEl) ikpScoreEl.textContent = data.ikp_score.toFixed(1);
  } catch (err) {
    console.error('Gagal mengambil metrik dashboard:', err);
  }
}

// 5. Modul Riwayat Kehadiran: Fetch & Render Tabel
async function fetchAttendances(query = '', userType = 'all') {
  const tbody = document.getElementById('attendance-table-body');
  if (!tbody) return;

  try {
    let url = '/api/v1/attendances?limit=100';
    if (query) url += `&search=${encodeURIComponent(query)}`;
    if (userType && userType !== 'all') url += `&user_type=${encodeURIComponent(userType)}`;

    const res = await fetch(url);
    if (!res.ok) return;

    const json = await res.json();
    if (json.status !== 'success') return;

    renderAttendanceRows(json.data);
  } catch (err) {
    console.error('Gagal memuat riwayat presensi:', err);
  }
}

function renderAttendanceRows(items) {
  const tbody = document.getElementById('attendance-table-body');
  if (!tbody) return;

  if (!items || items.length === 0) {
    tbody.innerHTML = `
      <tr>
        <td colspan="6" class="py-8 text-center text-gray-400">Belum ada catatan presensi kunjungan.</td>
      </tr>
    `;
    return;
  }

  tbody.innerHTML = items.map((item, idx) => {
    const num = String(idx + 1).padStart(2, '0');
    
    const isInternal = item.visitor_type === 'internal';
    const typeBadge = isInternal
      ? `<span class="px-2.5 py-1 rounded-full bg-primary/10 text-primary font-semibold text-[11px]">Internal BPK</span>`
      : `<span class="px-2.5 py-1 rounded-full bg-tertiary-fixed text-on-tertiary-fixed font-semibold text-[11px]">Eksternal</span>`;

    let methodBadge = `<span class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full bg-gray-100 text-gray-700 font-medium"><span class="material-symbols-outlined text-[14px]">person_check</span> Presensi Manual</span>`;
    if (item.verification_method === 'face_recognition') {
      methodBadge = `<span class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full bg-emerald-50 text-emerald-800 font-medium"><span class="material-symbols-outlined text-[14px]">face</span> Face Recognition</span>`;
    } else if (item.verification_method === 'qr_code') {
      methodBadge = `<span class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full bg-blue-50 text-blue-800 font-medium"><span class="material-symbols-outlined text-[14px]">qr_code_scanner</span> QR Code Kios</span>`;
    }

    const checkinDate = new Date(item.checkin_time);
    const timeStr = !isNaN(checkinDate.getTime())
      ? `${String(checkinDate.getHours()).padStart(2, '0')}:${String(checkinDate.getMinutes()).padStart(2, '0')} WIB`
      : '08:00 WIB';
    const gateLoc = item.gate_location || 'Lobby Utama';

    return `
      <tr class="hover:bg-surface-container-low/60 transition-colors">
        <td class="py-4 px-4 text-center font-bold text-gray-500">${num}</td>
        <td class="py-4 px-5">
          <div class="font-bold text-on-surface">${escapeHtml(item.visitor_name)}</div>
          <div class="text-on-surface-variant">${escapeHtml(item.institution || '-')}</div>
        </td>
        <td class="py-4 px-4">${typeBadge}</td>
        <td class="py-4 px-5 font-mono text-gray-700">${escapeHtml(item.nip_nik || '-')}</td>
        <td class="py-4 px-4">${methodBadge}</td>
        <td class="py-4 px-5">
          <div class="font-bold">${timeStr}</div>
          <div class="text-gray-500">${escapeHtml(gateLoc)}</div>
        </td>
      </tr>
    `;
  }).join('');
}

function exportAttendanceExcel() {
  showToast('Menyiapkan berkas Excel rekapitulasi daftar hadir...');
  window.open('/api/v1/attendances/export', '_blank');
}

// 6. Modul Sirkulasi & Booking Buku Fisik
async function fetchBookings(status = 'all', query = '') {
  const tbody = document.getElementById('booking-table-body');
  if (!tbody) return;

  try {
    let url = `/api/v1/bookings?status=${encodeURIComponent(status)}`;
    if (query) url += `&search=${encodeURIComponent(query)}`;

    const res = await fetch(url);
    if (!res.ok) return;

    const json = await res.json();
    if (json.status !== 'success') return;

    if (json.counts) {
      const allEl = document.getElementById('bk-count-all');
      const dipinjamEl = document.getElementById('bk-count-dipinjam');
      const dikembalikanEl = document.getElementById('bk-count-dikembalikan');
      const terlambatEl = document.getElementById('bk-count-terlambat');

      if (allEl) allEl.textContent = json.counts.all;
      if (dipinjamEl) dipinjamEl.textContent = json.counts.borrowed;
      if (dikembalikanEl) dikembalikanEl.textContent = json.counts.returned;
      if (terlambatEl) terlambatEl.textContent = json.counts.overdue;
    }

    renderBookingRows(json.data);
  } catch (err) {
    console.error('Gagal mengambil data sirkulasi booking:', err);
  }
}

function renderBookingRows(items) {
  const tbody = document.getElementById('booking-table-body');
  if (!tbody) return;

  if (!items || items.length === 0) {
    tbody.innerHTML = `
      <tr>
        <td colspan="6" class="py-8 text-center text-gray-400">Belum ada data booking & peminjaman buku.</td>
      </tr>
    `;
    return;
  }

  const now = new Date();

  tbody.innerHTML = items.map((b, idx) => {
    const num = idx + 1;
    const bookTitle = b.book ? b.book.title : 'Judul Buku';
    const bookCode = b.book ? (b.book.bmn_code || b.book.ddc_code || 'BMN') : 'BMN';
    const bookAuthor = b.book ? b.book.author : 'Penulis';
    const bookYear = b.book ? (b.book.publish_year || '2026') : '2026';

    const borrowDate = new Date(b.borrow_date);
    const dueDate = new Date(b.due_date);
    const borrowDateStr = formatDate(borrowDate);
    const dueDateStr = formatDate(dueDate);

    let durationBadge = '';
    const diffTime = dueDate.getTime() - now.getTime();
    const diffDays = Math.ceil(diffTime / (1000 * 60 * 60 * 24));

    if (b.status === 'returned') {
      durationBadge = `<span class="mt-1.5 inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full bg-emerald-50 border border-emerald-200 text-emerald-700 font-semibold text-[11px]">✓ Selesai</span>`;
    } else if (b.status === 'overdue' || diffDays < 0) {
      const daysLate = Math.abs(diffDays);
      durationBadge = `<span class="mt-1.5 inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full bg-rose-50 border border-rose-200 text-rose-700 font-semibold text-[11px]">⚠ Terlambat ${daysLate} Hari</span>`;
    } else {
      durationBadge = `<span class="mt-1.5 inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full bg-blue-50 border border-blue-200 text-blue-700 font-semibold text-[11px]">⏳ Sisa ${diffDays} Hari</span>`;
    }

    let statusBadge = '';
    let toggleBtnClass = '';
    let toggleBtnTitle = '';
    let toggleBtnIcon = '';

    if (b.status === 'returned') {
      const retDate = b.return_date ? new Date(b.return_date) : null;
      const retStr = retDate ? formatDateTime(retDate) : '';
      statusBadge = `
        <span class="px-3.5 py-1 rounded-full bg-[#16a34a] text-white font-bold text-[11px] inline-flex items-center gap-1 shadow-xs">
          <span class="material-symbols-outlined text-[14px]">check_circle</span> Sudah Dikembalikan
        </span>
        <div class="text-[11px] text-emerald-700 mt-1 font-medium">${retStr}</div>
      `;
      toggleBtnTitle = 'Kembalikan Status ke Dipinjam';
      toggleBtnClass = 'w-8 h-8 rounded-lg bg-amber-50 hover:bg-amber-100 border border-amber-300 text-gray-800 inline-flex items-center justify-center transition-all';
      toggleBtnIcon = '<span class="material-symbols-outlined text-[17px]">undo</span>';
    } else if (b.status === 'overdue') {
      statusBadge = `
        <span class="px-3.5 py-1 rounded-full bg-rose-600 text-white font-bold text-[11px] inline-flex items-center gap-1 shadow-xs">
          <span class="material-symbols-outlined text-[14px]">warning</span> Lewat 21 Hari
        </span>
        <div class="text-[11px] text-rose-600 mt-1 font-medium">Perlu Peringatan</div>
      `;
      toggleBtnTitle = 'Tandai Sudah Dikembalikan';
      toggleBtnClass = 'w-8 h-8 rounded-lg bg-emerald-50 hover:bg-emerald-100 border border-emerald-300 text-emerald-700 inline-flex items-center justify-center transition-all';
      toggleBtnIcon = '<span class="material-symbols-outlined text-[17px]">check_circle</span>';
    } else {
      statusBadge = `
        <span class="px-3.5 py-1 rounded-full bg-blue-600 text-white font-bold text-[11px] inline-flex items-center gap-1 shadow-xs">
          <span class="material-symbols-outlined text-[14px]">schedule</span> Sedang Dipinjam
        </span>
        <div class="text-[11px] text-gray-400 mt-1">Aktif di peminjam</div>
      `;
      toggleBtnTitle = 'Tandai Sudah Dikembalikan';
      toggleBtnClass = 'w-8 h-8 rounded-lg bg-emerald-50 hover:bg-emerald-100 border border-emerald-300 text-emerald-700 inline-flex items-center justify-center transition-all';
      toggleBtnIcon = '<span class="material-symbols-outlined text-[17px]">check_circle</span>';
    }

    const rowBg = b.status === 'overdue' ? 'bg-rose-50/15 hover:bg-rose-50/30' : 'hover:bg-gray-50/70';

    return `
      <tr data-id="${b.id}" data-status="${b.status}" class="booking-row ${rowBg} transition-colors">
        <td class="py-4 px-4 text-center font-semibold text-gray-400">${num}</td>
        <td class="py-4 px-4">
          <div class="font-bold text-gray-900 flex items-center gap-1.5 peminjam-name">
            <span class="material-symbols-outlined text-[16px] text-gray-400">account_circle</span> ${escapeHtml(b.borrower_name)}
          </div>
          <div class="flex items-center gap-1.5 mt-1 text-gray-600">
            <span>${escapeHtml(b.borrower_phone)}</span>
            <button onclick="sendReturnWarning(${b.id})" class="w-5 h-5 rounded bg-emerald-50 border border-emerald-200 text-emerald-600 inline-flex items-center justify-center hover:bg-emerald-100" title="Kirim Pesan WhatsApp">
              <span class="material-symbols-outlined text-[13px]">chat</span>
            </button>
          </div>
          <div class="flex items-center gap-1.5 mt-1 text-blue-600">
            <span>${escapeHtml(b.borrower_email)}</span>
            <button onclick="sendReturnWarning(${b.id})" class="w-5 h-5 rounded bg-blue-50 border border-blue-200 text-blue-600 inline-flex items-center justify-center hover:bg-blue-100" title="Kirim Surat Teguran Email">
              <span class="material-symbols-outlined text-[13px]">mail</span>
            </button>
          </div>
        </td>
        <td class="py-4 px-4">
          <span class="px-2 py-0.5 rounded bg-gray-100 border border-gray-200 text-gray-700 font-mono text-[11px] font-semibold">${escapeHtml(bookCode)}</span>
          <div class="font-bold text-gray-900 mt-1">${escapeHtml(bookTitle)}</div>
          <div class="text-gray-400 text-[11px] mt-0.5">✎ ${escapeHtml(bookAuthor)} • Th. ${escapeHtml(bookYear)}</div>
        </td>
        <td class="py-4 px-4">
          <div class="flex items-center justify-between max-w-[185px] text-[11px]">
            <span class="text-gray-400">Tgl Pinjam:</span>
            <span class="font-semibold text-gray-700">${borrowDateStr}</span>
          </div>
          <div class="flex items-center justify-between max-w-[185px] text-[11px] mt-0.5">
            <span class="text-gray-400">Batas 21 Hari:</span>
            <span class="font-bold text-gray-900">${dueDateStr}</span>
          </div>
          ${durationBadge}
        </td>
        <td class="py-4 px-4 text-center status-cell">
          ${statusBadge}
        </td>
        <td class="py-4 px-5 text-right">
          <div class="inline-flex items-center gap-1.5">
            <button onclick="sendReturnWarning(${b.id})" class="w-8 h-8 rounded-lg bg-amber-50 hover:bg-amber-100 border border-amber-300 text-amber-700 inline-flex items-center justify-center transition-all" title="Kirim Peringatan Teguran (WA & Email)">
              <span class="material-symbols-outlined text-[17px]">notifications_active</span>
            </button>
            <button onclick="toggleReturnStatus(${b.id})" class="${toggleBtnClass}" title="${toggleBtnTitle}">
              ${toggleBtnIcon}
            </button>
            <button onclick="printBookingReceipt(${b.id})" class="w-8 h-8 rounded-lg bg-blue-50 hover:bg-blue-100 border border-blue-200 text-blue-700 inline-flex items-center justify-center transition-all" title="Cetak Surat Tanda Terima A4">
              <span class="material-symbols-outlined text-[17px]">print</span>
            </button>
            <button onclick="deleteBookingRow(${b.id})" class="w-8 h-8 rounded-lg bg-rose-50 hover:bg-rose-100 border border-rose-200 text-rose-600 inline-flex items-center justify-center transition-all" title="Hapus Data">
              <span class="material-symbols-outlined text-[17px]">delete</span>
            </button>
          </div>
        </td>
      </tr>
    `;
  }).join('');
}

function filterBookings(status, btnEl) {
  currentBookingStatus = status;
  document.querySelectorAll('#booking-filter-tabs .bk-tab').forEach(t => {
    t.classList.remove('bg-gray-900', 'text-white');
  });
  if (btnEl) btnEl.classList.add('bg-gray-900', 'text-white');

  const searchInput = document.getElementById('bookingSearchInput');
  const q = searchInput ? searchInput.value.trim() : '';
  fetchBookings(status, q);
}

function searchBookingTable(query) {
  fetchBookings(currentBookingStatus, query.trim());
}

async function toggleReturnStatus(id) {
  try {
    const res = await fetch(`/api/v1/bookings/${id}/toggle-return`, { method: 'PATCH' });
    const json = await res.json();
    if (res.ok && json.status === 'success') {
      showToast(json.message);
      fetchBookings(currentBookingStatus);
      fetchDashboardMetrics();
    } else {
      showToast(json.message || 'Gagal memperbarui status buku.', 'error');
    }
  } catch (err) {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

async function sendReturnWarning(id) {
  try {
    const res = await fetch(`/api/v1/bookings/${id}/remind`, { method: 'POST' });
    const json = await res.json();
    if (res.ok && json.status === 'success') {
      showToast(`Peringatan keterlambatan dikirim ke WA & Email ${json.data.borrower_name}`);
      if (json.data.wa_link) {
        window.open(json.data.wa_link, '_blank');
      }
    } else {
      showToast(json.message || 'Gagal memproses pengingat.', 'error');
    }
  } catch (err) {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

function printBookingReceipt(id) {
  window.open(`/api/v1/bookings/${id}/receipt?format=html`, '_blank');
}

async function addBookingRow(form) {
  const peminjam = form.peminjam.value.trim();
  const telp = form.telp.value.trim();
  const email = form.email.value.trim();
  const kode = form.kode.value.trim();
  const buku = form.buku.value.trim();

  if (!peminjam || !telp || !email) {
    showToast('Mohon lengkapi seluruh formulir peminjaman.', 'error');
    return;
  }

  try {
    const res = await fetch('/api/v1/bookings', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        borrower_name: peminjam,
        borrower_phone: telp,
        borrower_email: email,
        book_code: kode,
        book_title: buku,
      }),
    });

    const json = await res.json();
    if (res.ok && json.status === 'success') {
      showToast('Booking peminjaman buku 21 hari berhasil dicatat.');
      form.reset();
      toggleModal('modalBookingBaru', false);
      fetchBookings(currentBookingStatus);
      fetchDashboardMetrics();
    } else {
      showToast(json.message || 'Gagal mencatat peminjaman.', 'error');
    }
  } catch (err) {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

async function deleteBookingRow(id) {
  if (!confirm('Apakah Anda yakin ingin menghapus catatan transaksi peminjaman ini?')) return;

  try {
    const res = await fetch(`/api/v1/bookings/${id}`, { method: 'DELETE' });
    const json = await res.json();
    if (res.ok && json.status === 'success') {
      showToast('Data peminjaman telah dihapus.');
      fetchBookings(currentBookingStatus);
      fetchDashboardMetrics();
    } else {
      showToast(json.message || 'Gagal menghapus data.', 'error');
    }
  } catch (err) {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

async function deleteAllBookings() {
  if (!confirm('PERINGATAN: Apakah Anda yakin ingin membersihkan seluruh data sirkulasi booking buku?')) return;

  try {
    const res = await fetch('/api/v1/bookings', { method: 'DELETE' });
    const json = await res.json();
    if (res.ok && json.status === 'success') {
      showToast('Seluruh riwayat booking buku telah dibersihkan.');
      fetchBookings(currentBookingStatus);
      fetchDashboardMetrics();
    } else {
      showToast(json.message || 'Gagal membersihkan data.', 'error');
    }
  } catch (err) {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

function exportBookingExcel() {
  showToast('Mengunduh Laporan_Sirkulasi_Buku.xlsx...');
  window.open('/api/v1/bookings/export', '_blank');
}

// 7. Modul Rencana Jadwal Kunjungan (Phase 5)
async function fetchVisits() {
  const tbody = document.getElementById('kunjungan-table-body');
  if (!tbody) return;

  try {
    const res = await fetch('/api/v1/visits');
    if (!res.ok) return;

    const json = await res.json();
    if (json.status !== 'success') return;

    renderVisitRows(json.data);
  } catch (err) {
    console.error('Gagal mengambil jadwal kunjungan:', err);
  }
}

function renderVisitRows(items) {
  const tbody = document.getElementById('kunjungan-table-body');
  if (!tbody) return;

  if (!items || items.length === 0) {
    tbody.innerHTML = `
      <tr>
        <td colspan="6" class="py-8 text-center text-gray-400">Belum ada agenda kunjungan kedinasan.</td>
      </tr>
    `;
    return;
  }

  tbody.innerHTML = items.map((v, idx) => {
    const num = String(idx + 1).padStart(2, '0');
    const vDate = new Date(v.visit_date);
    const jadwalStr = `${formatDate(vDate)} (${escapeHtml(v.time_slot || '09:00 WIB')})`;

    // Status Badge
    let statusBadge = '<span class="px-2.5 py-1 rounded-full bg-amber-100 text-amber-900 font-bold text-[11px]">Menunggu Verifikasi</span>';
    let actionBtn = '';

    const hasLetter = v.visit_letter_path && v.visit_letter_path.trim() !== '';

    if (v.status === 'confirmed') {
      statusBadge = '<span class="px-2.5 py-1 rounded-full bg-emerald-100 text-emerald-800 font-bold text-[11px]">Terkonfirmasi</span>';
      actionBtn = `
        <div class="inline-flex items-center gap-1.5">
          <span class="text-emerald-700 font-semibold text-[11px] mr-1">✓ Disetujui</span>
          <button onclick="rejectVisit(${v.id})" class="px-2.5 py-1 rounded-lg bg-red-600 hover:bg-red-700 text-white font-semibold text-[11px] inline-flex items-center gap-1 transition-all">
            <span class="material-symbols-outlined text-[14px]">block</span> Tolak
          </button>
        </div>
      `;
    } else if (v.status === 'rejected') {
      statusBadge = '<span class="px-2.5 py-1 rounded-full bg-red-100 text-red-800 font-bold text-[11px]">Ditolak</span>';
      actionBtn = `<span class="text-red-700 font-semibold text-[11px]">✕ Pengajuan Ditolak</span>`;
    } else {
      // Pending
      let verifyBtn = '';
      if (hasLetter) {
        verifyBtn = `
          <button onclick="verifyVisit(${v.id})" class="px-3 py-1 rounded-lg bg-emerald-600 hover:bg-emerald-700 text-white font-semibold text-[11px] inline-flex items-center gap-1 shadow-xs transition-all">
            <span class="material-symbols-outlined text-[14px]">check_circle</span> Verifikasi
          </button>
        `;
      } else {
        verifyBtn = `
          <button disabled class="px-3 py-1 rounded-lg bg-gray-200 text-gray-400 font-semibold text-[11px] inline-flex items-center gap-1 cursor-not-allowed" title="Surat Kunjungan belum diunggah pemohon">
            <span class="material-symbols-outlined text-[14px]">lock</span> Verifikasi
          </button>
        `;
      }

      actionBtn = `
        <div class="inline-flex items-center gap-1.5">
          ${verifyBtn}
          <button onclick="rejectVisit(${v.id})" class="px-3 py-1 rounded-lg bg-red-600 hover:bg-red-700 text-white font-semibold text-[11px] inline-flex items-center gap-1 transition-all">
            <span class="material-symbols-outlined text-[14px]">cancel</span> Tolak
          </button>
        </div>
      `;
    }

    const rowBg = v.status === 'rejected' ? 'bg-red-50/40 hover:bg-red-50/60' : 'hover:bg-surface-container-low/60';

    return `
      <tr class="${rowBg} transition-colors">
        <td class="py-4 px-4 text-center font-bold text-gray-500">${num}</td>
        <td class="py-4 px-4">
          <div class="font-bold text-on-surface instansi-name">${escapeHtml(v.institution_name)}</div>
          <div class="text-on-surface-variant">${escapeHtml(v.person_in_charge)}</div>
        </td>
        <td class="py-4 px-4">
          <span class="px-2.5 py-1 rounded-full bg-surface-container text-primary font-semibold">${escapeHtml(v.purpose)}</span>
        </td>
        <td class="py-4 px-4">
          <div class="font-bold">${jadwalStr}</div>
          <div class="text-gray-500">${escapeHtml(v.room_location)}</div>
        </td>
        <td class="py-4 px-4 text-center">${statusBadge}</td>
        <td class="py-4 px-4 text-right">${actionBtn}</td>
      </tr>
    `;
  }).join('');
}

async function verifyVisit(id) {
  try {
    const res = await fetch(`/api/v1/visits/${id}/confirm`, { method: 'PATCH' });
    const json = await res.json();
    if (res.ok && json.status === 'success') {
      showToast(json.message);
      if (json.wa_link) {
        window.open(json.wa_link, '_blank');
      }
      fetchVisits();
    } else {
      showToast(json.message || 'Gagal memverifikasi kunjungan.', 'error');
    }
  } catch (err) {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

async function rejectVisit(id) {
  const reason = prompt('Masukkan alasan penolakan kunjungan:', 'Jadwal ruangan penuh pada waktu yang diajukan');
  if (reason === null) return;

  try {
    const res = await fetch(`/api/v1/visits/${id}/reject`, {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ reason }),
    });
    const json = await res.json();
    if (res.ok && json.status === 'success') {
      showToast(json.message);
      fetchVisits();
    } else {
      showToast(json.message || 'Gagal menolak kunjungan.', 'error');
    }
  } catch (err) {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

async function addVisitRow(form) {
  const instansi = form.instansi.value.trim();
  const pj = form.pj.value.trim();
  const keperluan = form.keperluan.value;
  const ruangan = form.ruangan.value;

  if (!instansi || !pj) {
    showToast('Mohon lengkapi instansi dan penanggung jawab.', 'error');
    return;
  }

  try {
    const res = await fetch('/api/v1/visits', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        institution_name: instansi,
        person_in_charge: pj,
        purpose: keperluan,
        room_location: ruangan,
      }),
    });

    const json = await res.json();
    if (res.ok && json.status === 'success') {
      showToast('Jadwal kunjungan baru berhasil ditambahkan.');
      form.reset();
      toggleModal('modal-input-kunjungan', false);
      fetchVisits();
    } else {
      showToast(json.message || 'Gagal menambahkan kunjungan.', 'error');
    }
  } catch (err) {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

// 8. Modul Master Katalog Buku Fisik (Phase 5)
async function fetchBooks(category = 'all', query = '') {
  const tbody = document.getElementById('katalog-buku-tbody');
  if (!tbody) return;

  try {
    let url = `/api/v1/books?category=${encodeURIComponent(category)}`;
    if (query) url += `&search=${encodeURIComponent(query)}`;

    const res = await fetch(url);
    if (!res.ok) return;

    const json = await res.json();
    if (json.status !== 'success') return;

    renderBookRows(json.data);
  } catch (err) {
    console.error('Gagal memuat katalog buku:', err);
  }
}

function renderBookRows(items) {
  const tbody = document.getElementById('katalog-buku-tbody');
  if (!tbody) return;

  if (!items || items.length === 0) {
    tbody.innerHTML = `
      <tr>
        <td colspan="6" class="py-8 text-center text-gray-400">Belum ada koleksi buku pada kategori ini.</td>
      </tr>
    `;
    return;
  }

  tbody.innerHTML = items.map((book, idx) => {
    const num = String(idx + 1).padStart(2, '0');
    const catName = book.category ? book.category.name : 'Umum';

    // Badge Kategori
    let catBadgeColor = 'bg-amber-100 text-amber-900';
    if (catName.includes('Hukum')) catBadgeColor = 'bg-blue-100 text-blue-900';
    else if (catName.includes('Teknologi')) catBadgeColor = 'bg-purple-100 text-purple-900';
    else if (catName.includes('Manajemen')) catBadgeColor = 'bg-emerald-100 text-emerald-900';

    const stockText = book.stock_available > 0
      ? `<span class="text-emerald-700 font-semibold book-stock">Tersedia (${book.stock_available} Eks)</span>`
      : `<span class="text-secondary font-semibold book-stock">Dipinjam (0 Eks)</span>`;

    return `
      <tr data-id="${book.id}" data-category="${escapeHtml(catName)}" class="book-row hover:bg-surface-container-low/60 transition-colors">
        <td class="py-4 px-4 text-center font-bold text-gray-500">${num}</td>
        <td class="py-4 px-4">
          <div class="font-serif-title text-sm font-bold text-primary book-title">${escapeHtml(book.title)}</div>
          <div class="font-semibold mt-0.5 book-author">${escapeHtml(book.author)}</div>
        </td>
        <td class="py-4 px-4">
          <span class="px-2.5 py-1 rounded-full ${catBadgeColor} font-bold text-[11px] book-cat">${escapeHtml(catName)}</span>
        </td>
        <td class="py-4 px-4">
          <span class="px-2 py-1 rounded bg-surface-container text-primary font-mono font-bold book-ddc">${escapeHtml(book.ddc_code || '-')}</span>
          <div class="text-gray-500 mt-1">${escapeHtml(book.shelf_location || 'Rak Utama')}</div>
        </td>
        <td class="py-4 px-4">
          <div class="font-bold">BMN: ${escapeHtml(book.bmn_code || '-')}</div>
          ${stockText}
        </td>
        <td class="py-4 px-4 text-right">
          <button onclick="openEditBookModal(${book.id})" class="px-3 py-1.5 rounded-lg bg-surface-container hover:bg-primary hover:text-white text-primary font-semibold text-[11px] inline-flex items-center gap-1 transition-all">
            <span class="material-symbols-outlined text-[15px]">edit</span> Edit
          </button>
        </td>
      </tr>
    `;
  }).join('');
}

function filterBooksByCategory(category, btnEl) {
  currentBookCategory = category;
  document.querySelectorAll('#book-category-filters .cat-pill').forEach(pill => {
    pill.classList.remove('bg-primary', 'text-on-primary', 'shadow-xs');
    pill.classList.add('bg-surface-container', 'text-on-surface-variant');
  });
  if (btnEl) {
    btnEl.classList.add('bg-primary', 'text-on-primary', 'shadow-xs');
    btnEl.classList.remove('bg-surface-container', 'text-on-surface-variant');
  }

  const labelEl = document.getElementById('activeCategoryLabel');
  if (labelEl) {
    labelEl.textContent = category === 'all' ? 'Menampilkan: Semua Kategori' : `Menampilkan: Kategori ${category}`;
  }

  fetchBooks(category);
}

async function openEditBookModal(bookId) {
  currentEditingBookId = bookId;
  try {
    const row = document.querySelector(`.book-row[data-id="${bookId}"]`);
    if (!row) return;

    document.getElementById('editBookTitle').value = row.querySelector('.book-title').textContent.trim();
    document.getElementById('editBookAuthor').value = row.querySelector('.book-author').textContent.trim();
    
    const cat = row.getAttribute('data-category');
    const catSelect = document.getElementById('editBookCategory');
    if (catSelect) {
      if (cat.includes('Keuangan')) catSelect.value = 'Keuangan';
      else if (cat.includes('Hukum')) catSelect.value = 'Hukum';
      else if (cat.includes('Teknologi')) catSelect.value = 'Teknologi Informasi';
      else if (cat.includes('Manajemen')) catSelect.value = 'Manajemen';
    }

    document.getElementById('editBookDdc').value = row.querySelector('.book-ddc').textContent.trim();
    document.getElementById('editBookStock').value = row.querySelector('.book-stock').textContent.trim();

    toggleModal('modalEditBuku', true);
  } catch (err) {
    console.error('Gagal membuka modal edit:', err);
  }
}

async function saveEditedBook() {
  if (!currentEditingBookId) return;

  const title = document.getElementById('editBookTitle').value.trim();
  const author = document.getElementById('editBookAuthor').value.trim();
  const categoryName = document.getElementById('editBookCategory').value;
  const ddc = document.getElementById('editBookDdc').value.trim();

  try {
    const res = await fetch(`/api/v1/books/${currentEditingBookId}`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        title,
        author,
        category_name: categoryName,
        ddc_code: ddc,
      }),
    });

    const json = await res.json();
    if (res.ok && json.status === 'success') {
      toggleModal('modalEditBuku', false);
      showToast('Perubahan metadata buku berhasil disimpan.');
      fetchBooks(currentBookCategory);
    } else {
      showToast(json.message || 'Gagal menyimpan perubahan.', 'error');
    }
  } catch (err) {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

// 9. Modul Repositori PDF Digital (Phase 5)
async function fetchDigitalCollections() {
  const tbody = document.getElementById('digital-table-body');
  if (!tbody) return;

  try {
    const res = await fetch('/api/v1/collections');
    if (!res.ok) return;

    const json = await res.json();
    if (json.status !== 'success') return;

    renderDigitalRows(json.data);
  } catch (err) {
    console.error('Gagal memuat koleksi PDF:', err);
  }
}

function renderDigitalRows(items) {
  const tbody = document.getElementById('digital-table-body');
  if (!tbody) return;

  if (!items || items.length === 0) {
    tbody.innerHTML = `
      <tr>
        <td colspan="5" class="py-8 text-center text-gray-400">Belum ada repositori naskah digital.</td>
      </tr>
    `;
    return;
  }

  tbody.innerHTML = items.map((doc, idx) => {
    const num = String(idx + 1).padStart(2, '0');
    const catName = doc.category ? doc.category.name : 'Publik';
    const reg = doc.reg_number || 'SIKD-BPK';

    return `
      <tr class="hover:bg-surface-container-low/60 transition-colors">
        <td class="py-4 px-4 text-center font-bold text-gray-500">${num}</td>
        <td class="py-4 px-5">
          <div class="font-bold text-on-surface">${escapeHtml(doc.title)}</div>
          <div class="text-primary font-semibold mt-0.5">Reg: ${escapeHtml(reg)} • Publik SIKD</div>
        </td>
        <td class="py-4 px-4">
          <span class="px-3 py-1 rounded-full bg-secondary-container/15 text-primary font-semibold">${escapeHtml(catName)}</span>
        </td>
        <td class="py-4 px-4">
          <div class="font-bold">${escapeHtml(doc.file_size || '10 MB')}</div>
          <div class="text-gray-500">${doc.page_count} Halaman</div>
        </td>
        <td class="py-4 px-5 text-right">
          <button onclick="readSecurePDF(${doc.id})" class="px-3.5 py-1.5 rounded-full bg-primary text-on-primary font-semibold inline-flex items-center gap-1 hover:bg-primary-container transition-all">
            <span class="material-symbols-outlined text-[15px]">visibility</span> Baca PDF
          </button>
        </td>
      </tr>
    `;
  }).join('');
}

async function readSecurePDF(id) {
  try {
    const res = await fetch(`/api/v1/collections/${id}/view`);
    const json = await res.json();
    if (res.ok && json.status === 'success') {
      showToast(`Membuka Secure In-App PDF Viewer (Watermark: ${json.security.watermark_text})`);
    } else {
      showToast('Gagal memuat dokumen PDF.', 'error');
    }
  } catch (err) {
    showToast('Terjadi kesalahan membuka PDF.', 'error');
  }
}

// 10. Filter Real-time Tabel Halaman Aktif
function filterCurrentTable(query) {
  const q = query.toLowerCase();
  const activeSection = document.querySelector('.view-section:not(.hidden)');
  if (!activeSection) return;

  const rows = activeSection.querySelectorAll('tbody tr');
  rows.forEach(row => {
    row.style.display = row.textContent.toLowerCase().includes(q) ? '' : 'none';
  });
}

// 11. Modal & Toast Helper
function toggleModal(modalId, show) {
  const modal = document.getElementById(modalId);
  if (!modal) return;
  if (show) modal.classList.remove('hidden');
  else modal.classList.add('hidden');
}

function showToast(message, type = 'success') {
  const toast = document.getElementById('toast');
  const toastMsg = document.getElementById('toast-msg');
  const toastIcon = document.getElementById('toast-icon');

  if (!toast || !toastMsg) return;

  toastMsg.textContent = message;
  if (toastIcon) {
    if (type === 'error') {
      toastIcon.textContent = 'error';
      toastIcon.className = 'material-symbols-outlined text-rose-500 text-[18px]';
    } else {
      toastIcon.textContent = 'check_circle';
      toastIcon.className = 'material-symbols-outlined text-[#22C55E] text-[18px]';
    }
  }

  toast.classList.remove('hidden');
  toast.classList.add('flex');

  setTimeout(() => {
    toast.classList.add('hidden');
    toast.classList.remove('flex');
  }, 3400);
}

function togglePasswordVisibility() {
  const pwdInput = document.getElementById('passwordInput');
  const eyeIcon = document.getElementById('pwdEyeIcon');
  if (!pwdInput || !eyeIcon) return;
  pwdInput.type = pwdInput.type === 'password' ? 'text' : 'password';
  eyeIcon.textContent = pwdInput.type === 'password' ? 'visibility' : 'visibility_off';
}

function escapeHtml(str) {
  if (!str) return '';
  return str.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');
}

function formatDate(d) {
  if (!d || isNaN(d.getTime())) return '-';
  const months = ['Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun', 'Jul', 'Ags', 'Sep', 'Okt', 'Nov', 'Des'];
  const day = String(d.getDate()).padStart(2, '0');
  const month = months[d.getMonth()];
  const year = d.getFullYear();
  return `${day} ${month} ${year}`;
}

function formatDateTime(d) {
  if (!d || isNaN(d.getTime())) return '-';
  const months = ['Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun', 'Jul', 'Ags', 'Sep', 'Okt', 'Nov', 'Des'];
  const day = String(d.getDate()).padStart(2, '0');
  const month = months[d.getMonth()];
  const year = d.getFullYear();
  const hours = String(d.getHours()).padStart(2, '0');
  const mins = String(d.getMinutes()).padStart(2, '0');
  return `${day} ${month} ${year}, ${hours}:${mins} WIB`;
}

// 12. Modul Survey Kepuasan Pemustaka (Phase 6 - Sistem 5-Emoji IKP)
const EMOJI_MAP = {
  1: { emoji: '😡', label: 'Sangat Buruk', color: 'text-red-500' },
  2: { emoji: '😟', label: 'Buruk', color: 'text-orange-500' },
  3: { emoji: '😐', label: 'Cukup', color: 'text-amber-500' },
  4: { emoji: '🙂', label: 'Baik', color: 'text-blue-500' },
  5: { emoji: '🤩', label: 'Sangat Baik', color: 'text-emerald-500' }
};

async function fetchSurveys() {
  const tbody = document.getElementById('rating-table-body');
  if (!tbody) return;

  try {
    const res = await fetch('/api/v1/surveys');
    if (!res.ok) return;

    const json = await res.json();
    if (json.status !== 'success') return;

    const stats = json.stats;
    const items = json.data;

    // Render Stats
    const avgScoreEl = document.getElementById('avg-rating-score');
    const avgCountEl = document.getElementById('avg-rating-count');
    if (avgScoreEl) avgScoreEl.textContent = stats.avg_score.toFixed(1);
    if (avgCountEl) avgCountEl.textContent = `RATA-RATA KEPUASAN (${stats.total} RATING)`;

    // Render 5 Emojis Counter
    for (let i = 1; i <= 5; i++) {
      const cEl = document.getElementById(`count-${i}`);
      if (cEl) {
        cEl.textContent = stats.counts[i] || 0;
        const labelEl = cEl.nextElementSibling;
        if (labelEl) {
          const pct = stats.percentages[i] || 0;
          labelEl.textContent = `${EMOJI_MAP[i].label.toUpperCase()} (${pct}%)`;
        }
      }
    }

    renderSurveyRows(items);
  } catch (err) {
    console.error('Gagal memuat survey kepuasan:', err);
  }
}

function renderSurveyRows(items) {
  const tbody = document.getElementById('rating-table-body');
  if (!tbody) return;

  if (!items || items.length === 0) {
    tbody.innerHTML = `
      <tr>
        <td colspan="7" class="py-8 text-center text-gray-400">Belum ada riwayat ulasan rating pemustaka.</td>
      </tr>
    `;
    return;
  }

  tbody.innerHTML = items.map((s, idx) => {
    const num = idx + 1;
    const em = EMOJI_MAP[s.rating_emoji] || { emoji: '⭐', label: `Skor ${s.rating_emoji}` };
    const vType = s.visitor_type === 'internal'
      ? `<span class="px-2.5 py-0.5 rounded-full bg-primary/10 text-primary font-semibold text-[11px]">Internal BPK</span>`
      : `<span class="px-2.5 py-0.5 rounded-full bg-amber-50 text-amber-800 font-semibold text-[11px]">Eksternal</span>`;

    const createdAt = new Date(s.created_at);
    const dateStr = formatDateTime(createdAt);

    return `
      <tr class="hover:bg-gray-50/70 transition-colors">
        <td class="py-4 px-6 text-center font-bold text-gray-400">${num}</td>
        <td class="py-4 px-4 font-bold text-gray-900">${escapeHtml(s.visitor_name)}</td>
        <td class="py-4 px-4">${vType}</td>
        <td class="py-4 px-4">
          <span class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-gray-100 text-gray-800 font-bold text-xs">
            <span class="text-base">${em.emoji}</span> ${s.rating_emoji} (${em.label})
          </span>
        </td>
        <td class="py-4 px-4 text-gray-600 max-w-xs truncate">${escapeHtml(s.feedback_text || '-')}</td>
        <td class="py-4 px-4 text-gray-500 font-mono text-[11px]">${dateStr}</td>
        <td class="py-4 px-6 text-right">
          <button onclick="deleteSingleRating(${s.id})" class="w-8 h-8 rounded-lg bg-rose-50 hover:bg-rose-100 border border-rose-200 text-rose-600 inline-flex items-center justify-center transition-all" title="Hapus Ulasan">
            <span class="material-symbols-outlined text-[17px]">delete</span>
          </button>
        </td>
      </tr>
    `;
  }).join('');
}

async function deleteSingleRating(id) {
  if (!confirm('Apakah Anda yakin ingin menghapus rating ulasan ini?')) return;

  try {
    const res = await fetch(`/api/v1/surveys/${id}`, { method: 'DELETE' });
    const json = await res.json();
    if (res.ok && json.status === 'success') {
      showToast(json.message);
      fetchSurveys();
      fetchDashboardMetrics();
    } else {
      showToast(json.message || 'Gagal menghapus rating.', 'error');
    }
  } catch (err) {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

async function deleteAllRatings() {
  if (!confirm('PERINGATAN: Apakah Anda yakin ingin menghapus SELURUH riwayat rating kepuasan pemustaka?')) return;

  try {
    const res = await fetch('/api/v1/surveys', { method: 'DELETE' });
    const json = await res.json();
    if (res.ok && json.status === 'success') {
      showToast(json.message);
      fetchSurveys();
      fetchDashboardMetrics();
    } else {
      showToast(json.message || 'Gagal membersihkan survei.', 'error');
    }
  } catch (err) {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

function exportSurveyCSV() {
  showToast('Mengunduh Riwayat_Rating_Kepuasan.csv...');
  window.open('/api/v1/surveys/export?format=csv', '_blank');
}

// 13. Modul Pusat Laporan & Riwayat Arsip Bulanan (Phase 6)
function exportBundleData() {
  showToast('Menyiapkan Berkas Excel 5-Sheet Terpadu Semua Modul...');
  window.open('/api/v1/reports/bundle', '_blank');
}

function exportVisitExcel() {
  showToast('Mengunduh Laporan_Jadwal_Kunjungan.xlsx...');
  window.open('/api/v1/visits/export', '_blank');
}

function exportModuleReport(module, format) {
  if (format === 'excel') {
    if (module === 'attendances') exportAttendanceExcel();
    else if (module === 'bookings') exportBookingExcel();
    else if (module === 'visits') exportVisitExcel();
    else if (module === 'surveys') exportSurveyCSV();
  } else if (format === 'print') {
    showToast(`Membuka Dokumen Cetak Standar A4 Modul ${module.toUpperCase()}...`);
    window.open(`/api/v1/reports/${module}/print`, '_blank');
  }
}

async function fetchArchives() {
  const tbody = document.getElementById('arsip-bulanan-tbody');
  if (!tbody) return;

  try {
    const res = await fetch('/api/v1/archives');
    if (!res.ok) return;

    const json = await res.json();
    if (json.status !== 'success') return;

    renderArchiveRows(json.data);
  } catch (err) {
    console.error('Gagal mengambil data arsip bulanan:', err);
  }
}

function renderArchiveRows(items) {
  const tbody = document.getElementById('arsip-bulanan-tbody');
  if (!tbody) return;

  if (!items || items.length === 0) {
    tbody.innerHTML = `
      <tr>
        <td colspan="5" class="py-8 text-center text-gray-400">Belum ada riwayat arsip rekapitulasi bulanan tersimpan.</td>
      </tr>
    `;
    return;
  }

  tbody.innerHTML = items.map((a, idx) => {
    const num = idx + 1;
    const archivedDate = new Date(a.archived_at);
    const dateStr = formatDateTime(archivedDate);

    return `
      <tr class="hover:bg-gray-50/70 transition-colors">
        <td class="py-4 px-6 font-bold text-gray-400 text-center">${num}</td>
        <td class="py-4 px-4">
          <div class="font-bold text-gray-900">${escapeHtml(a.period_label)}</div>
          <div class="text-[11px] text-gray-400 font-mono mt-0.5">Kode: ${escapeHtml(a.period_month)} • ${dateStr}</div>
        </td>
        <td class="py-4 px-4 text-center">
          <span class="px-3 py-1 rounded-full bg-blue-50 border border-blue-200 text-blue-700 font-bold text-xs">
            ${a.total_activities} Record Terarsip
          </span>
        </td>
        <td class="py-4 px-4 text-center">
          <span class="px-3 py-1 rounded-full bg-emerald-50 border border-emerald-200 text-emerald-700 font-bold text-xs inline-flex items-center gap-1">
            <span class="material-symbols-outlined text-[14px]">verified</span> ${escapeHtml(a.status || 'Tersimpan')}
          </span>
        </td>
        <td class="py-4 px-6 text-right">
          <div class="inline-flex items-center gap-1.5">
            <button onclick="exportArchive(${a.id})" class="px-3 py-1.5 rounded-lg bg-emerald-600 hover:bg-emerald-700 text-white font-semibold text-xs inline-flex items-center gap-1 shadow-xs transition-all" title="Unduh CSV">
              <span class="material-symbols-outlined text-[15px]">download</span> Unduh CSV
            </button>
            <button onclick="deleteArchiveRow(${a.id})" class="w-8 h-8 rounded-lg bg-rose-50 hover:bg-rose-100 border border-rose-200 text-rose-600 inline-flex items-center justify-center transition-all" title="Hapus Arsip">
              <span class="material-symbols-outlined text-[17px]">delete</span>
            </button>
          </div>
        </td>
      </tr>
    `;
  }).join('');
}

function exportArchive(id) {
  showToast('Mengunduh Berkas Rekapitulasi Arsip Bulanan...');
  window.open(`/api/v1/archives/${id}/export`, '_blank');
}

async function deleteArchiveRow(id) {
  if (!confirm('Apakah Anda yakin ingin menghapus catatan arsip bulanan ini?')) return;

  try {
    const res = await fetch(`/api/v1/archives/${id}`, { method: 'DELETE' });
    const json = await res.json();
    if (res.ok && json.status === 'success') {
      showToast(json.message);
      fetchArchives();
    } else {
      showToast(json.message || 'Gagal menghapus arsip.', 'error');
    }
  } catch (err) {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}
