/**
 * Portal LION CMS v2.4 • BPK RI Perwakilan Provinsi Lampung
 * Client-side Controller & API Integration
 */

// Global State
let currentUser = null;
let currentEditingBookId = null;
let currentBookingStatus = 'all';
let currentBookCategory = 'all';
let cachedBookings = [];
let cachedVisits = [];
let cachedBooks = [];
let selectedBookingForReminder = null;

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

function confirmLogout() {
  toggleModal('modalConfirmLogout', true);
}

async function executeLogout() {
  toggleModal('modalConfirmLogout', false);
  await logoutSystem();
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

    const activeGrowthEl = document.getElementById('dash-active-growth');
    const overdueBadgeEl = document.getElementById('dash-overdue-badge');
    const ikpBadgeEl = document.getElementById('dash-ikp-badge');
    const rekapMonthEl = document.getElementById('dash-rekap-month');

    if (activeBorrowsEl) activeBorrowsEl.textContent = data.active_borrows;
    if (overdueCountEl) overdueCountEl.textContent = data.overdue_count;
    if (faceAttEl) faceAttEl.textContent = data.face_attendance_count;
    if (manualAttEl) manualAttEl.textContent = data.manual_attendance_count;
    if (ikpScoreEl) ikpScoreEl.textContent = data.ikp_score.toFixed(1);

    if (activeGrowthEl && data.active_borrows_growth) activeGrowthEl.textContent = data.active_borrows_growth;
    if (overdueBadgeEl && data.overdue_count !== undefined) overdueBadgeEl.textContent = data.overdue_count > 0 ? `${data.overdue_count} Lewat 21 Hari` : 'Tertib Sirkulasi';
    if (ikpBadgeEl && data.ikp_reviews_count !== undefined) ikpBadgeEl.textContent = `${data.ikp_reviews_count} Rating Masuk`;
    if (rekapMonthEl && data.current_month) rekapMonthEl.textContent = data.current_month;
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

function openAddAttendanceModal() {
  const form = document.querySelector('#modalTambahPresensi form');
  if (form) form.reset();
  toggleModal('modalTambahPresensi', true);
}

async function submitNewAttendance(form) {
  const visitorName = form.visitor_name.value.trim();
  const visitorType = form.visitor_type.value;
  const nipNik = form.nip_nik ? form.nip_nik.value.trim() : '';
  const institution = form.institution ? form.institution.value.trim() : '';
  const verificationMethod = form.verification_method ? form.verification_method.value : 'manual';
  const gateLocation = form.gate_location ? form.gate_location.value : 'Resepsionis TU';

  if (!visitorName) {
    showToast('Nama pemustaka wajib diisi.', 'error');
    return;
  }

  try {
    const res = await fetch('/api/v1/attendances', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        visitor_name: visitorName,
        visitor_type: visitorType,
        nip_nik: nipNik,
        institution: institution,
        verification_method: verificationMethod,
        gate_location: gateLocation,
      }),
    });
    const json = await res.json();
    if (res.ok && json.status === 'success') {
      showToast('Presensi kehadiran pemustaka berhasil dicatat ke database.');
      form.reset();
      toggleModal('modalTambahPresensi', false);
      fetchAttendances();
      fetchDashboardMetrics();
    } else {
      showToast(json.message || 'Gagal menyimpan presensi.', 'error');
    }
  } catch (err) {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

async function deleteAttendanceRow(id) {
  if (!confirm('Hapus catatan presensi kunjungan ini dari database?')) return;
  try {
    const res = await fetch(`/api/v1/attendances/${id}`, { method: 'DELETE' });
    const json = await res.json();
    if (res.ok && json.status === 'success') {
      showToast(json.message || 'Catatan presensi berhasil dihapus.');
      fetchAttendances();
      fetchDashboardMetrics();
    } else {
      showToast(json.message || 'Gagal menghapus presensi.', 'error');
    }
  } catch (err) {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

function renderAttendanceRows(items) {
  const tbody = document.getElementById('attendance-table-body');
  if (!tbody) return;

  if (!items || items.length === 0) {
    tbody.innerHTML = `
      <tr>
        <td colspan="7" class="py-8 text-center text-gray-400">Belum ada catatan presensi kunjungan.</td>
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
        <td class="py-4 px-4 text-right">
          <button onclick="deleteAttendanceRow(${item.id})" class="w-8 h-8 rounded-lg bg-rose-50 hover:bg-rose-100 border border-rose-200 text-rose-600 inline-flex items-center justify-center transition-all" title="Hapus Presensi">
            <span class="material-symbols-outlined text-[16px]">delete</span>
          </button>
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

    cachedBookings = json.data || [];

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

    renderBookingRows(cachedBookings);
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
    const bookTitle = b.book ? b.book.title : (b.book_title || 'Judul Buku');
    const bookCode = b.book ? (b.book.bmn_code || b.book.ddc_code || 'BMN') : (b.book_code || 'BMN');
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
    if (b.status === 'returned') {
      const retDate = b.return_date ? new Date(b.return_date) : null;
      const retStr = retDate ? formatDateTime(retDate) : '';
      statusBadge = `
        <span class="px-3.5 py-1 rounded-full bg-[#16a34a] text-white font-bold text-[11px] inline-flex items-center gap-1 shadow-xs">
          <span class="material-symbols-outlined text-[14px]">check_circle</span> Sudah Dikembalikan
        </span>
        <div class="text-[11px] text-emerald-700 mt-1 font-medium">${retStr}</div>
      `;
    } else if (b.status === 'overdue') {
      statusBadge = `
        <span class="px-3.5 py-1 rounded-full bg-rose-600 text-white font-bold text-[11px] inline-flex items-center gap-1 shadow-xs">
          <span class="material-symbols-outlined text-[14px]">warning</span> Lewat 21 Hari
        </span>
        <div class="text-[11px] text-rose-600 mt-1 font-medium">Perlu Peringatan</div>
      `;
    } else {
      statusBadge = `
        <span class="px-3.5 py-1 rounded-full bg-blue-600 text-white font-bold text-[11px] inline-flex items-center gap-1 shadow-xs">
          <span class="material-symbols-outlined text-[14px]">schedule</span> Sedang Dipinjam
        </span>
        <div class="text-[11px] text-gray-400 mt-1">Aktif di peminjam</div>
      `;
    }

    const rowBg = b.status === 'overdue' ? 'bg-rose-50/15 hover:bg-rose-50/30' : 'hover:bg-gray-50/70';

    return `
      <tr data-id="${b.id}" data-status="${b.status}" class="booking-row ${rowBg} transition-colors">
        <td class="py-4 px-4 text-center font-semibold text-gray-400">${num}</td>
        
        <!-- KOLOM NAMA PEMINJAM & KONTAK (TEKS POLOS, TANPA IKON TAMBAHAN SESUAI POIN 4) -->
        <td class="py-4 px-4">
          <div class="font-bold text-gray-900 flex items-center gap-1.5 peminjam-name">
            <span class="material-symbols-outlined text-[16px] text-gray-400">account_circle</span> ${escapeHtml(b.borrower_name)}
          </div>
          <div class="text-xs text-gray-600 mt-1 font-mono">
            ${escapeHtml(b.borrower_phone)}
          </div>
          <div class="text-[11px] text-gray-500 mt-0.5">
            ${escapeHtml(b.borrower_email)}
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

        <!-- KOLOM AKSI: DROPDOWN MENU / TOMBOL TITIK TIGA (SESUAI POIN 3) -->
        <td class="py-4 px-5 text-right relative">
          <div class="inline-block text-left relative">
            <button onclick="toggleBookingActionMenu(event, ${b.id})" type="button" class="w-8 h-8 rounded-lg bg-gray-50 hover:bg-gray-100 border border-gray-200 text-gray-700 inline-flex items-center justify-center transition-all shadow-2xs font-bold" title="Pilihan Aksi">
              <span class="material-symbols-outlined text-[19px]">more_vert</span>
            </button>
            <div id="booking-menu-${b.id}" class="booking-action-dropdown hidden absolute right-0 mt-1.5 w-52 bg-white rounded-xl shadow-xl border border-gray-100 py-1.5 z-30 text-left fade-in">
              <button onclick="openReminderModal(${b.id})" class="w-full px-3.5 py-2 text-xs text-amber-700 hover:bg-amber-50 flex items-center gap-2 font-medium transition-colors">
                <span class="material-symbols-outlined text-[16px]">notifications_active</span> Kirim Peringatan
              </button>
              <button onclick="toggleReturnStatus(${b.id}); closeAllBookingMenus();" class="w-full px-3.5 py-2 text-xs text-gray-700 hover:bg-gray-50 flex items-center gap-2 font-medium transition-colors">
                <span class="material-symbols-outlined text-[16px] text-emerald-600">${b.status === 'returned' ? 'undo' : 'check_circle'}</span> ${b.status === 'returned' ? 'Batal Kembali' : 'Tandai Dikembalikan'}
              </button>
              <button onclick="printBookingReceipt(${b.id}); closeAllBookingMenus();" class="w-full px-3.5 py-2 text-xs text-blue-700 hover:bg-blue-50 flex items-center gap-2 font-medium transition-colors">
                <span class="material-symbols-outlined text-[16px]">print</span> Cetak Resi A4
              </button>
              <div class="border-t border-gray-100 my-1"></div>
              <button onclick="deleteBookingRow(${b.id}); closeAllBookingMenus();" class="w-full px-3.5 py-2 text-xs text-rose-600 hover:bg-rose-50 flex items-center gap-2 font-medium transition-colors">
                <span class="material-symbols-outlined text-[16px]">delete</span> Hapus Data
              </button>
            </div>
          </div>
        </td>
      </tr>
    `;
  }).join('');
}

// Controller Dropdown Titik Tiga (⋮) & Modal Peringatan (WA / Email)
function toggleBookingActionMenu(event, id) {
  event.stopPropagation();
  const menu = document.getElementById(`booking-menu-${id}`);
  const isHidden = menu ? menu.classList.contains('hidden') : true;
  closeAllBookingMenus();
  if (menu && isHidden) {
    menu.classList.remove('hidden');
  }
}

function closeAllBookingMenus() {
  document.querySelectorAll('.booking-action-dropdown').forEach(m => m.classList.add('hidden'));
}

document.addEventListener('click', () => {
  closeAllBookingMenus();
});

function openReminderModal(id) {
  closeAllBookingMenus();
  const b = cachedBookings.find(item => item.id === id);
  if (!b) return;
  selectedBookingForReminder = b;

  const nameEl = document.getElementById('warnModalName');
  const bookEl = document.getElementById('warnModalBook');
  const dueEl = document.getElementById('warnModalDue');
  const statusEl = document.getElementById('warnModalStatus');

  if (nameEl) nameEl.textContent = b.borrower_name;
  if (bookEl) bookEl.textContent = b.book ? b.book.title : (b.book_title || 'Buku Perpustakaan');
  if (dueEl) dueEl.textContent = formatDate(new Date(b.due_date));

  const now = new Date();
  const diffDays = Math.ceil((new Date(b.due_date).getTime() - now.getTime()) / (1000 * 60 * 60 * 24));
  if (statusEl) {
    if (diffDays < 0) {
      statusEl.textContent = `Terlambat ${Math.abs(diffDays)} Hari (Lewat 21 Hari)`;
      statusEl.className = 'font-bold text-rose-600';
    } else {
      statusEl.textContent = `Tersisa ${diffDays} Hari`;
      statusEl.className = 'font-bold text-blue-600';
    }
  }

  const btnWA = document.getElementById('btnWarnWhatsApp');
  const btnEmail = document.getElementById('btnWarnEmail');

  if (btnWA) {
    btnWA.onclick = () => {
      sendReminderDirect('whatsapp', b);
    };
  }
  if (btnEmail) {
    btnEmail.onclick = () => {
      sendReminderDirect('email', b);
    };
  }

  toggleModal('modalPeringatanBooking', true);
}

function sendReminderDirect(channel, b) {
  const bookTitle = b.book ? b.book.title : (b.book_title || 'Buku Perpustakaan');
  const dueDateStr = formatDate(new Date(b.due_date));

  if (channel === 'whatsapp') {
    let phone = (b.borrower_phone || '').replace(/[^0-9]/g, '');
    if (phone.startsWith('0')) phone = '62' + phone.substring(1);
    const msg = `*PEMBERITAHUAN PERPUSTAKAAN LION BPK RI LAMPUNG*\n\nYth. Bapak/Ibu *${b.borrower_name}*,\n\nKami menginformasikan masa peminjaman 21 hari buku:\n📖 *${bookTitle}*\nJatuh tempo: *${dueDateStr}*.\n\nMohon untuk segera mengembalikan buku atau mengonfirmasi status peminjaman kepada pustakawan.\n\nTerima kasih.`;
    const waUrl = `https://wa.me/${phone}?text=${encodeURIComponent(msg)}`;
    window.open(waUrl, '_blank');
    toggleModal('modalPeringatanBooking', false);
    showToast(`Mengarahkan ke WhatsApp peminjam (${b.borrower_name}).`);
  } else if (channel === 'email') {
    const subject = `Peringatan Jatuh Tempo Peminjaman Buku LION - BPK RI: ${bookTitle}`;
    const body = `Yth. Bapak/Ibu ${b.borrower_name},\n\nKami menginformasikan batas waktu peminjaman 21 hari untuk buku:\n- Judul: ${bookTitle}\n- Tanggal Jatuh Tempo: ${dueDateStr}\n\nMohon kesediaan Bapak/Ibu untuk segera mengembalikan koleksi tersebut ke Perpustakaan LION BPK RI Perwakilan Provinsi Lampung.\n\nSalam hormat,\nPengelola Perpustakaan LION BPK RI Lampung`;
    const mailtoUrl = `mailto:${encodeURIComponent(b.borrower_email)}?subject=${encodeURIComponent(subject)}&body=${encodeURIComponent(body)}`;
    window.location.href = mailtoUrl;
    toggleModal('modalPeringatanBooking', false);
    showToast(`Membuka aplikasi email untuk ${b.borrower_email}.`);
  }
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
      fetchBooks(currentBookCategory);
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
      fetchBooks(currentBookCategory);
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

    cachedVisits = json.data || [];
    renderVisitRows(cachedVisits);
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

    // Tombol Lihat Surat Permohonan Kunjungan (Poin 5)
    const viewLetterBtn = `
      <button onclick="viewVisitLetter(${v.id})" class="px-2.5 py-1 rounded-lg bg-blue-50 hover:bg-blue-100 border border-blue-200 text-blue-700 font-semibold text-[11px] inline-flex items-center gap-1 transition-all" title="Lihat Surat Permohonan">
        <span class="material-symbols-outlined text-[14px]">description</span> Lihat Surat
      </button>
    `;

    const deleteVisitBtn = `
      <button onclick="deleteVisitRow(${v.id})" class="w-7 h-7 rounded-lg bg-rose-50 hover:bg-rose-100 text-rose-600 inline-flex items-center justify-center transition-all ml-0.5" title="Hapus Agenda Kunjungan">
        <span class="material-symbols-outlined text-[15px]">delete</span>
      </button>
    `;

    if (v.status === 'confirmed') {
      statusBadge = '<span class="px-2.5 py-1 rounded-full bg-emerald-100 text-emerald-800 font-bold text-[11px]">Terkonfirmasi</span>';
      actionBtn = `
        <div class="inline-flex items-center gap-1.5 justify-end">
          ${viewLetterBtn}
          <span class="text-emerald-700 font-semibold text-[11px] mr-1">✓ Disetujui</span>
          <button onclick="rejectVisit(${v.id})" class="px-2.5 py-1 rounded-lg bg-red-600 hover:bg-red-700 text-white font-semibold text-[11px] inline-flex items-center gap-1 transition-all">
            <span class="material-symbols-outlined text-[14px]">block</span> Tolak
          </button>
          ${deleteVisitBtn}
        </div>
      `;
    } else if (v.status === 'rejected') {
      statusBadge = '<span class="px-2.5 py-1 rounded-full bg-red-100 text-red-800 font-bold text-[11px]">Ditolak</span>';
      actionBtn = `
        <div class="inline-flex items-center gap-1.5 justify-end">
          ${viewLetterBtn}
          <span class="text-red-700 font-semibold text-[11px]">✕ Ditolak</span>
          ${deleteVisitBtn}
        </div>
      `;
    } else {
      // Pending
      let verifyBtn = '';
      if (hasLetter) {
        verifyBtn = `
          <button onclick="verifyVisit(${v.id})" class="px-3 py-1 rounded-lg bg-emerald-600 hover:bg-emerald-700 text-white font-semibold text-[11px] inline-flex items-center gap-1 shadow-xs transition-all">
            <span class="material-symbols-outlined text-[14px]">check_circle</span> Setujui
          </button>
        `;
      } else {
        verifyBtn = `
          <button disabled class="px-3 py-1 rounded-lg bg-gray-200 text-gray-400 font-semibold text-[11px] inline-flex items-center gap-1 cursor-not-allowed" title="Surat Kunjungan belum diunggah pemohon">
            <span class="material-symbols-outlined text-[14px]">lock</span> Setujui
          </button>
        `;
      }

      actionBtn = `
        <div class="inline-flex items-center gap-1.5 justify-end">
          ${viewLetterBtn}
          ${verifyBtn}
          <button onclick="rejectVisit(${v.id})" class="px-3 py-1 rounded-lg bg-red-600 hover:bg-red-700 text-white font-semibold text-[11px] inline-flex items-center gap-1 transition-all">
            <span class="material-symbols-outlined text-[14px]">cancel</span> Tolak
          </button>
          ${deleteVisitBtn}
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

// Verifikasi Jadwal Kunjungan (HAPUS REDIRECT WA SESUAI POIN 5)
async function verifyVisit(id) {
  try {
    const res = await fetch(`/api/v1/visits/${id}/confirm`, { method: 'PATCH' });
    const json = await res.json();
    if (res.ok && json.status === 'success') {
      showToast('Permohonan jadwal kunjungan telah disetujui.');
      // CATATAN: Redirect WhatsApp telah dihilangkan sesuai instruksi Poin 5.
      fetchVisits();
      fetchDashboardMetrics();
    } else {
      showToast(json.message || 'Gagal memverifikasi kunjungan.', 'error');
    }
  } catch (err) {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

// Pratinjau Surat Permohonan Kunjungan (Poin 5)
function viewVisitLetter(id) {
  const v = cachedVisits.find(item => item.id === id);
  if (!v) return;

  const instansiEl = document.getElementById('suratModalInstansi');
  const perihalEl = document.getElementById('suratModalPerihal');
  const nomorEl = document.getElementById('suratModalNomor');
  const jadwalEl = document.getElementById('suratModalJadwal');
  const ruanganEl = document.getElementById('suratModalRuangan');
  const pjEl = document.getElementById('suratModalPj');
  const keperluanEl = document.getElementById('suratModalKeperluan');
  const ttdEl = document.getElementById('suratModalTtd');

  const vDate = new Date(v.visit_date);
  const jadwalStr = `${formatDate(vDate)} (${v.time_slot || '09:00 WIB'})`;

  if (instansiEl) instansiEl.textContent = v.institution_name || 'INSTANSI PEMOHON';
  if (perihalEl) perihalEl.textContent = `Perihal: Permohonan Kunjungan & Audiensi Perpustakaan - ${v.purpose || 'Riset/Studi Banding'}`;
  if (nomorEl) nomorEl.textContent = `Nomor Agenda: REG-KNJ/${v.id}/BPK-LPG/2026`;
  if (jadwalEl) jadwalEl.textContent = jadwalStr;
  if (ruanganEl) ruanganEl.textContent = v.room_location || 'Ruang Baca LION';
  if (pjEl) pjEl.textContent = v.person_in_charge || '-';
  if (keperluanEl) keperluanEl.textContent = v.purpose || '-';
  if (ttdEl) ttdEl.textContent = `${v.person_in_charge || 'Penanggung Jawab'} (${v.institution_name || 'Instansi'})`;

  toggleModal('modalLihatSuratKunjungan', true);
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
      fetchDashboardMetrics();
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

  const formData = new FormData(form);
  formData.set('institution_name', instansi);
  formData.set('person_in_charge', pj);
  formData.set('purpose', keperluan);
  formData.set('room_location', ruangan);
  if (form.phone) formData.set('phone', form.phone.value.trim());
  if (form.email) formData.set('email', form.email.value.trim());
  if (form.visit_date && form.visit_date.value) formData.set('visit_date', form.visit_date.value);
  if (form.time_slot) formData.set('time_slot', form.time_slot.value);
  if (form.total_visitor) formData.set('total_visitor', form.total_visitor.value);
  if (form.visit_letter && form.visit_letter.files && form.visit_letter.files[0]) {
    formData.set('visit_letter', form.visit_letter.files[0]);
  }

  try {
    const res = await fetch('/api/v1/visits', {
      method: 'POST',
      body: formData,
    });

    const json = await res.json();
    if (res.ok && json.status === 'success') {
      showToast('Jadwal kunjungan baru berhasil disimpan ke database.');
      form.reset();
      toggleModal('modal-input-kunjungan', false);
      fetchVisits();
      fetchDashboardMetrics();
    } else {
      showToast(json.message || 'Gagal menambahkan kunjungan.', 'error');
    }
  } catch (err) {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

async function deleteVisitRow(id) {
  if (!confirm('Apakah Anda yakin ingin menghapus jadwal permohonan kunjungan ini?')) return;
  try {
    const res = await fetch(`/api/v1/visits/${id}`, { method: 'DELETE' });
    const json = await res.json();
    if (res.ok && json.status === 'success') {
      showToast(json.message || 'Jadwal kunjungan berhasil dihapus.');
      fetchVisits();
      fetchDashboardMetrics();
    } else {
      showToast(json.message || 'Gagal menghapus jadwal kunjungan.', 'error');
    }
  } catch (err) {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}


// 8. Modul Master Katalog Buku Fisik (Sesuai Layout Gambar 1 & Gambar 2)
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

    cachedBooks = json.data || [];
    renderBookRows(cachedBooks);
    populateBookingBookDropdown();
  } catch (err) {
    console.error('Gagal memuat katalog buku:', err);
  }
}

// Render Tabel Katalog Buku (SESUAI PERSIS STRUKTUR KOLOM PADA GAMBAR 1)
function renderBookRows(items) {
  const tbody = document.getElementById('katalog-buku-tbody');
  if (!tbody) return;

  if (!items || items.length === 0) {
    tbody.innerHTML = `
      <tr>
        <td colspan="8" class="py-8 text-center text-gray-400">Belum ada koleksi buku pada kategori ini.</td>
      </tr>
    `;
    return;
  }

  tbody.innerHTML = items.map((book, idx) => {
    const num = idx + 1;
    const catName = book.category ? book.category.name : 'Audit Keuangan';
    const coverSrc = book.cover_url || '/assets/images/default-book.png';
    const editionText = book.edition || 'Cetakan ke-1';
    const publisherText = book.publisher || 'BPK RI Lampung';
    const isbnText = book.isbn || '-';
    const ddcText = book.ddc_code || '-';
    
    // Status Stok Hijau Sesuai Gambar 1
    const stockBadge = book.stock_available > 0
      ? `<span class="px-3 py-1 rounded-full bg-emerald-50 border border-emerald-200 text-emerald-700 font-bold text-xs inline-flex items-center">${book.stock_available} Tersedia</span>`
      : `<span class="px-3 py-1 rounded-full bg-rose-50 border border-rose-200 text-rose-700 font-bold text-xs inline-flex items-center">0 Tersedia</span>`;

    return `
      <tr data-id="${book.id}" class="hover:bg-gray-50/70 transition-colors">
        <!-- 1. NO -->
        <td class="py-4 px-4 text-center font-bold text-gray-400">${num}</td>

        <!-- 2. COVER (Thumbnail rounded) -->
        <td class="py-4 px-4 text-center">
          <img src="${escapeHtml(coverSrc)}" alt="Cover" class="w-10 h-12 object-cover rounded-md shadow-xs border border-gray-200 mx-auto" onerror="this.onerror=null; this.src='/static/images/default-book.png';">
        </td>

        <!-- 3. JUDUL BUKU & PENGARANG -->
        <td class="py-4 px-4">
          <div class="font-bold text-gray-900 text-sm">${escapeHtml(book.title)}</div>
          <div class="text-xs text-gray-500 mt-0.5 flex items-center gap-1">
            <span class="material-symbols-outlined text-[14px]">person</span> ${escapeHtml(book.author)}
          </div>
        </td>

        <!-- 4. CALL NUMBER / NO BUKU -->
        <td class="py-4 px-4 text-center">
          <span class="px-3 py-1 rounded-md bg-gray-100 text-gray-800 font-mono text-xs font-semibold">${escapeHtml(ddcText)}</span>
        </td>

        <!-- 5. EDISI / PENERBIT -->
        <td class="py-4 px-4">
          <div class="text-xs"><strong class="text-gray-900 font-bold">Ed:</strong> ${escapeHtml(editionText)}</div>
          <div class="text-xs text-gray-500 mt-0.5">${escapeHtml(publisherText)}</div>
        </td>

        <!-- 6. SUBJEK / ISBN -->
        <td class="py-4 px-4">
          <div class="text-xs font-bold text-amber-800">${escapeHtml(catName)}</div>
          <div class="text-[11px] text-gray-400 font-mono mt-0.5">ISBN: ${escapeHtml(isbnText)}</div>
        </td>

        <!-- 7. STOK (Pill Hijau) -->
        <td class="py-4 px-4 text-center">
          ${stockBadge}
        </td>

        <!-- 8. AKSI (Tombol Edit Biru & Hapus Merah Sesuai Gambar 1) -->
        <td class="py-4 px-4 text-center">
          <div class="inline-flex items-center gap-2">
            <button onclick="openEditBookModal(${book.id})" class="w-8 h-8 rounded-lg bg-blue-50 hover:bg-blue-100 border border-blue-200 text-blue-600 inline-flex items-center justify-center transition-all" title="Edit Buku">
              <span class="material-symbols-outlined text-[17px]">edit_square</span>
            </button>
            <button onclick="deleteBookRow(${book.id})" class="w-8 h-8 rounded-lg bg-rose-50 hover:bg-rose-100 border border-rose-200 text-rose-600 inline-flex items-center justify-center transition-all" title="Hapus Buku">
              <span class="material-symbols-outlined text-[17px]">delete</span>
            </button>
          </div>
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

// Buka Modal Edit Buku (Mengisi Seluruh Field Sesuai Gambar 2)
function openEditBookModal(bookId) {
  currentEditingBookId = bookId;
  const book = cachedBooks.find(b => b.id === bookId);
  if (!book) return;

  document.getElementById('editBookTitle').value = book.title || '';
  document.getElementById('editBookDdc').value = book.ddc_code || '';
  document.getElementById('editBookAuthor').value = book.author || '';
  
  const catSelect = document.getElementById('editBookCategory');
  if (catSelect) {
    const catName = book.category ? book.category.name : '';
    if (catName.includes('Hukum')) catSelect.value = 'Hukum';
    else if (catName.includes('Teknologi')) catSelect.value = 'Teknologi Informasi';
    else if (catName.includes('Manajemen')) catSelect.value = 'Manajemen';
    else if (catName.includes('Pemeriksaan')) catSelect.value = 'Pemeriksaan & Audit';
    else catSelect.value = 'Keuangan';
  }

  document.getElementById('editBookStock').value = book.stock_total || book.stock_available || 1;
  document.getElementById('editBookEdition').value = book.edition || 'Cetakan ke-1';
  document.getElementById('editBookPublisher').value = book.publisher || '';
  document.getElementById('editBookIsbn').value = book.isbn || '';
  document.getElementById('editBookLanguage').value = book.language || 'Indonesia';
  document.getElementById('editBookYear').value = book.publish_year || '2026';
  document.getElementById('editBookDesc').value = book.physical_desc || '250 Halaman ; 24 cm.';
  document.getElementById('editBookCoverUrl').value = book.cover_url || '';

  const fileInput = document.getElementById('editBookCoverFile');
  if (fileInput) fileInput.value = '';

  toggleModal('modalEditBuku', true);
}

// Simpan Perubahan Edit Buku ke Database (Permanen)
async function saveEditedBook() {
  if (!currentEditingBookId) return;

  const title = document.getElementById('editBookTitle').value.trim();
  const ddc = document.getElementById('editBookDdc').value.trim();
  const author = document.getElementById('editBookAuthor').value.trim();
  const categoryName = document.getElementById('editBookCategory').value;
  const stock = parseInt(document.getElementById('editBookStock').value, 10) || 1;
  const edition = document.getElementById('editBookEdition').value.trim();
  const publisher = document.getElementById('editBookPublisher').value.trim();
  const isbn = document.getElementById('editBookIsbn').value.trim();
  const language = document.getElementById('editBookLanguage').value.trim();
  const year = document.getElementById('editBookYear').value.trim();
  const desc = document.getElementById('editBookDesc').value.trim();
  let coverUrl = document.getElementById('editBookCoverUrl').value;

  // Handle Unggah Cover Baru jika dipilih
  const fileInput = document.getElementById('editBookCoverFile');
  if (fileInput && fileInput.files && fileInput.files[0]) {
    const formData = new FormData();
    formData.append('cover', fileInput.files[0]);
    try {
      const upRes = await fetch('/api/v1/books/upload-cover', {
        method: 'POST',
        body: formData,
      });
      if (upRes.ok) {
        const upJson = await upRes.json();
        if (upJson.status === 'success' && upJson.cover_url) {
          coverUrl = upJson.cover_url;
        }
      }
    } catch (e) {
      console.warn('Gagal mengunggah berkas cover:', e);
    }
  }

  // Hitung penyesuaian stok yang tersedia agar sinkron dengan buku yang sedang dipinjam
  const editingBook = cachedBooks.find(b => b.id === currentEditingBookId);
  const oldTotal = editingBook ? (editingBook.stock_total || 1) : stock;
  const oldAvail = editingBook ? (editingBook.stock_available != null ? editingBook.stock_available : oldTotal) : stock;
  const currentlyBorrowed = Math.max(0, oldTotal - oldAvail);
  const newAvailable = Math.max(0, Math.min(stock, stock - currentlyBorrowed));

  try {
    const res = await fetch(`/api/v1/books/${currentEditingBookId}`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        title,
        ddc_code: ddc,
        author,
        category_name: categoryName,
        stock_total: stock,
        stock_available: newAvailable,
        edition,
        publisher,
        isbn,
        language,
        publish_year: year,
        physical_desc: desc,
        cover_url: coverUrl,
      }),
    });

    const json = await res.json();
    if (res.ok && json.status === 'success') {
      toggleModal('modalEditBuku', false);
      showToast('Perubahan data buku fisik berhasil diperbarui di database.');
      fetchBooks(currentBookCategory);
      fetchDashboardMetrics();
    } else {
      showToast(json.message || 'Gagal menyimpan perubahan.', 'error');
    }
  } catch (err) {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

// Buka Modal Tambah Buku Baru
function openAddBookModal() {
  const form = document.querySelector('#modalTambahBuku form');
  if (form) form.reset();
  toggleModal('modalTambahBuku', true);
}

// Submit Tambah Buku Baru ke Database (Permanen)
async function submitNewBook() {
  const title = document.getElementById('addBookTitle').value.trim();
  const ddc = document.getElementById('addBookDdc').value.trim();
  const author = document.getElementById('addBookAuthor').value.trim();
  const categoryName = document.getElementById('addBookCategory').value;
  const stock = parseInt(document.getElementById('addBookStock').value, 10) || 1;
  const edition = document.getElementById('addBookEdition').value.trim();
  const publisher = document.getElementById('addBookPublisher').value.trim();
  const isbn = document.getElementById('addBookIsbn').value.trim();
  const language = document.getElementById('addBookLanguage').value.trim();
  const year = document.getElementById('addBookYear').value.trim();
  const desc = document.getElementById('addBookDesc').value.trim();
  let coverUrl = '/assets/images/default-book.png';

  const fileInput = document.getElementById('addBookCoverFile');
  if (fileInput && fileInput.files && fileInput.files[0]) {
    const formData = new FormData();
    formData.append('cover', fileInput.files[0]);
    try {
      const upRes = await fetch('/api/v1/books/upload-cover', {
        method: 'POST',
        body: formData,
      });
      if (upRes.ok) {
        const upJson = await upRes.json();
        if (upJson.status === 'success' && upJson.cover_url) {
          coverUrl = upJson.cover_url;
        }
      }
    } catch (e) {
      console.warn('Gagal mengunggah berkas cover:', e);
    }
  }

  try {
    const res = await fetch('/api/v1/books', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        title,
        ddc_code: ddc,
        author,
        category_name: categoryName,
        stock_total: stock,
        stock_available: stock,
        edition,
        publisher,
        isbn,
        language,
        publish_year: year,
        physical_desc: desc,
        cover_url: coverUrl,
      }),
    });

    const json = await res.json();
    if (res.ok && json.status === 'success') {
      toggleModal('modalTambahBuku', false);
      showToast('Buku baru berhasil ditambahkan ke katalog inventaris.');
      fetchBooks(currentBookCategory);
      fetchDashboardMetrics();
    } else {
      showToast(json.message || 'Gagal menambahkan buku baru.', 'error');
    }
  } catch (err) {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

// Hapus Buku Fisik dari Database (Poin 1 & 6)
async function deleteBookRow(bookId) {
  const book = cachedBooks.find(b => b.id === bookId);
  const title = book ? book.title : 'buku ini';
  if (!confirm(`Apakah Anda yakin ingin menghapus "${title}" dari katalog perpustakaan?`)) return;

  try {
    const res = await fetch(`/api/v1/books/${bookId}`, { method: 'DELETE' });
    const json = await res.json();
    if (res.ok && json.status === 'success') {
      showToast('Buku berhasil dihapus dari database katalog.');
      fetchBooks(currentBookCategory);
      fetchDashboardMetrics();
    } else {
      showToast(json.message || 'Gagal menghapus buku.', 'error');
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
          <div class="inline-flex items-center gap-1.5 justify-end">
            <button onclick="readSecurePDF(${doc.id})" class="px-3 py-1.5 rounded-full bg-primary text-on-primary font-semibold inline-flex items-center gap-1 hover:bg-primary-container transition-all">
              <span class="material-symbols-outlined text-[15px]">visibility</span> Baca PDF
            </button>
            <button onclick="deleteDigitalDoc(${doc.id})" class="w-8 h-8 rounded-full bg-rose-50 hover:bg-rose-100 text-rose-600 inline-flex items-center justify-center transition-all" title="Hapus Dokumen">
              <span class="material-symbols-outlined text-[16px]">delete</span>
            </button>
          </div>
        </td>
      </tr>
    `;
  }).join('');
}

function openAddDigitalModal() {
  const form = document.querySelector('#modalTambahKoleksiDigital form');
  if (form) form.reset();
  toggleModal('modalTambahKoleksiDigital', true);
}

async function submitNewDigitalDoc(form) {
  const title = form.title.value.trim();
  if (!title) {
    showToast('Judul dokumen digital wajib diisi.', 'error');
    return;
  }

  const formData = new FormData(form);

  try {
    const res = await fetch('/api/v1/collections', {
      method: 'POST',
      body: formData,
    });
    const json = await res.json();
    if (res.ok && json.status === 'success') {
      showToast(json.message || 'Naskah digital berhasil disimpan ke database.');
      form.reset();
      toggleModal('modalTambahKoleksiDigital', false);
      fetchDigitalCollections();
    } else {
      showToast(json.message || 'Gagal menyimpan naskah digital.', 'error');
    }
  } catch (err) {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

async function deleteDigitalDoc(id) {
  if (!confirm('Apakah Anda yakin ingin menghapus dokumen digital ini secara permanen dari database?')) return;
  try {
    const res = await fetch(`/api/v1/collections/${id}`, { method: 'DELETE' });
    const json = await res.json();
    if (res.ok && json.status === 'success') {
      showToast(json.message || 'Dokumen digital berhasil dihapus.');
      fetchDigitalCollections();
    } else {
      showToast(json.message || 'Gagal menghapus dokumen digital.', 'error');
    }
  } catch (err) {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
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

function openAddSurveyModal() {
  const form = document.querySelector('#modalTambahSurvei form');
  if (form) form.reset();
  toggleModal('modalTambahSurvei', true);
}

async function submitNewSurvey(form) {
  const visitorName = form.visitor_name.value.trim();
  const visitorType = form.visitor_type.value;
  const ratingEl = form.querySelector('input[name="rating_emoji"]:checked');
  const rating = ratingEl ? parseInt(ratingEl.value, 10) : 5;
  const feedback = form.feedback_text.value.trim();

  if (!visitorName) {
    showToast('Nama pengunjung wajib diisi.', 'error');
    return;
  }

  try {
    const res = await fetch('/api/v1/surveys', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        visitor_name: visitorName,
        visitor_type: visitorType,
        rating_emoji: rating,
        feedback_text: feedback,
      }),
    });
    const json = await res.json();
    if (res.ok && json.status === 'success') {
      showToast('Ulasan survei pemustaka berhasil dicatat ke database.');
      form.reset();
      toggleModal('modalTambahSurvei', false);
      fetchSurveys();
      fetchDashboardMetrics();
    } else {
      showToast(json.message || 'Gagal menyimpan ulasan.', 'error');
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

async function triggerGenerateArchive() {
  showToast('Memproses rekapitulasi arsip bulanan dari database...');
  try {
    const res = await fetch('/api/v1/archives/generate', { method: 'POST' });
    const json = await res.json();
    if (res.ok && json.status === 'success') {
      showToast(json.message);
      fetchArchives();
    } else {
      showToast(json.message || 'Gagal membuat arsip bulanan.', 'error');
    }
  } catch (err) {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

function populateBookingBookDropdown() {
  const select = document.getElementById('bookingBookSelect');
  if (!select) return;
  select.innerHTML = '<option value="">-- Pilih Buku Tersedia --</option>' +
    cachedBooks.map(b => `<option value="${b.id}" data-code="${escapeHtml(b.ddc_code || b.bmn_code || '')}" data-title="${escapeHtml(b.title)}">${escapeHtml(b.title)} (${b.ddc_code || '-'} | Tersedia: ${b.stock_available})</option>`).join('');
}

function syncBookingBookFields(selectEl) {
  const opt = selectEl.options[selectEl.selectedIndex];
  if (!opt || !opt.value) return;
  const kodeInput = document.getElementById('bookingFormKode');
  const judulInput = document.getElementById('bookingFormJudul');
  if (kodeInput) kodeInput.value = opt.getAttribute('data-code') || '';
  if (judulInput) judulInput.value = opt.getAttribute('data-title') || '';
}

