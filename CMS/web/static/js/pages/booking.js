import { apiRequest } from '../core/api.js';
import { state } from '../core/state.js';
import { escapeHtml, formatDate, formatDateTime } from '../core/utils.js';
import { toggleModal } from '../components/modal.js';
import { showToast } from '../components/toast.js';
import { fetchDashboardMetrics } from './dashboard.js';
import { fetchBooks } from './book.js';

export async function fetchBookings(status = 'all', query = '') {
  const tbody = document.getElementById('booking-table-body');
  if (!tbody) return;

  try {
    let url = `/api/v1/bookings?status=${encodeURIComponent(status)}`;
    if (query) url += `&search=${encodeURIComponent(query)}`;

    const { ok, data: json } = await apiRequest(url);
    if (!ok || json?.status !== 'success') return;

    state.cachedBookings = json.data || [];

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

    renderBookingRows(state.cachedBookings);
  } catch (err) {
    console.error('Gagal mengambil data sirkulasi booking:', err);
  }
}

export function renderBookingRows(items) {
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

export function toggleBookingActionMenu(event, id) {
  event.stopPropagation();
  const menu = document.getElementById(`booking-menu-${id}`);
  const isHidden = menu ? menu.classList.contains('hidden') : true;
  closeAllBookingMenus();
  if (menu && isHidden) {
    menu.classList.remove('hidden');
  }
}

export function closeAllBookingMenus() {
  document.querySelectorAll('.booking-action-dropdown').forEach((m) => m.classList.add('hidden'));
}

export function initBookingMenuListener() {
  document.addEventListener('click', () => {
    closeAllBookingMenus();
  });
}

export function openReminderModal(id) {
  closeAllBookingMenus();
  const b = state.cachedBookings.find((item) => item.id === id);
  if (!b) return;
  state.selectedBookingForReminder = b;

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
    btnWA.onclick = () => sendReminderDirect('whatsapp', b);
  }
  if (btnEmail) {
    btnEmail.onclick = () => sendReminderDirect('email', b);
  }

  toggleModal('modalPeringatanBooking', true);
}

export function sendReminderDirect(channel, b) {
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

export function filterBookings(status, btnEl) {
  state.currentBookingStatus = status;
  document.querySelectorAll('#booking-filter-tabs .bk-tab').forEach((t) => {
    t.classList.remove('bg-gray-900', 'text-white');
  });
  if (btnEl) btnEl.classList.add('bg-gray-900', 'text-white');

  const searchInput = document.getElementById('bookingSearchInput');
  const q = searchInput ? searchInput.value.trim() : '';
  fetchBookings(status, q);
}

export function searchBookingTable(query) {
  fetchBookings(state.currentBookingStatus, query.trim());
}

export async function toggleReturnStatus(id) {
  try {
    const { ok, data: json } = await apiRequest(`/api/v1/bookings/${id}/toggle-return`, { method: 'PATCH' });
    if (ok && json?.status === 'success') {
      showToast(json.message);
      fetchBookings(state.currentBookingStatus);
      fetchBooks(state.currentBookCategory);
      fetchDashboardMetrics();
    } else {
      showToast(json?.message || 'Gagal memperbarui status buku.', 'error');
    }
  } catch {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

export async function sendReturnWarning(id) {
  try {
    const { ok, data: json } = await apiRequest(`/api/v1/bookings/${id}/remind`, { method: 'POST' });
    if (ok && json?.status === 'success') {
      showToast(`Peringatan keterlambatan dikirim ke WA & Email ${json.data.borrower_name}`);
      if (json.data.wa_link) {
        window.open(json.data.wa_link, '_blank');
      }
    } else {
      showToast(json?.message || 'Gagal memproses pengingat.', 'error');
    }
  } catch {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

export function printBookingReceipt(id) {
  window.open(`/api/v1/bookings/${id}/receipt?format=html`, '_blank');
}

export async function addBookingRow(form) {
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
    const { ok, data: json } = await apiRequest('/api/v1/bookings', {
      method: 'POST',
      body: {
        borrower_name: peminjam,
        borrower_phone: telp,
        borrower_email: email,
        book_code: kode,
        book_title: buku,
      },
    });

    if (ok && json?.status === 'success') {
      showToast('Booking peminjaman buku 21 hari berhasil dicatat.');
      form.reset();
      toggleModal('modalBookingBaru', false);
      fetchBookings(state.currentBookingStatus);
      fetchBooks(state.currentBookCategory);
      fetchDashboardMetrics();
    } else {
      showToast(json?.message || 'Gagal mencatat peminjaman.', 'error');
    }
  } catch {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

export async function deleteBookingRow(id) {
  if (!confirm('Apakah Anda yakin ingin menghapus catatan transaksi peminjaman ini?')) return;

  try {
    const { ok, data: json } = await apiRequest(`/api/v1/bookings/${id}`, { method: 'DELETE' });
    if (ok && json?.status === 'success') {
      showToast('Data peminjaman telah dihapus.');
      fetchBookings(state.currentBookingStatus);
      fetchDashboardMetrics();
    } else {
      showToast(json?.message || 'Gagal menghapus data.', 'error');
    }
  } catch {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

export async function deleteAllBookings() {
  if (!confirm('PERINGATAN: Apakah Anda yakin ingin membersihkan seluruh data sirkulasi booking buku?')) return;

  try {
    const { ok, data: json } = await apiRequest('/api/v1/bookings', { method: 'DELETE' });
    if (ok && json?.status === 'success') {
      showToast('Seluruh riwayat booking buku telah dibersihkan.');
      fetchBookings(state.currentBookingStatus);
      fetchDashboardMetrics();
    } else {
      showToast(json?.message || 'Gagal membersihkan data.', 'error');
    }
  } catch {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

export function exportBookingExcel() {
  showToast('Mengunduh Laporan_Sirkulasi_Buku.xlsx...');
  window.open('/api/v1/bookings/export', '_blank');
}

export function populateBookingBookDropdown() {
  const select = document.getElementById('bookingBookSelect');
  if (!select) return;
  select.innerHTML = '<option value="">-- Pilih Buku Tersedia --</option>' +
    state.cachedBooks.map((b) => `<option value="${b.id}" data-code="${escapeHtml(b.ddc_code || b.bmn_code || '')}" data-title="${escapeHtml(b.title)}">${escapeHtml(b.title)} (${b.ddc_code || '-'} | Tersedia: ${b.stock_available})</option>`).join('');
}

export function syncBookingBookFields(selectEl) {
  const opt = selectEl.options[selectEl.selectedIndex];
  if (!opt || !opt.value) return;
  const kodeInput = document.getElementById('bookingFormKode');
  const judulInput = document.getElementById('bookingFormJudul');
  if (kodeInput) kodeInput.value = opt.getAttribute('data-code') || '';
  if (judulInput) judulInput.value = opt.getAttribute('data-title') || '';
}

