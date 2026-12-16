import { apiRequest } from '../core/api.js';
import { state } from '../core/state.js';
import { escapeHtml } from '../core/utils.js';
import { toggleModal } from '../components/modal.js';
import { showToast } from '../components/toast.js';
import { fetchDashboardMetrics } from './dashboard.js';
import { populateBookingBookDropdown } from './booking.js';

export async function fetchBooks(category = 'all', query = '') {
  const tbody = document.getElementById('katalog-buku-tbody');
  if (!tbody) return;

  try {
    let url = `/api/v1/books?category=${encodeURIComponent(category)}`;
    if (query) url += `&search=${encodeURIComponent(query)}`;

    const { ok, data: json } = await apiRequest(url);
    if (!ok || json?.status !== 'success') return;

    state.cachedBooks = json.data || [];
    renderBookRows(state.cachedBooks);
    populateBookingBookDropdown();
  } catch (err) {
    console.error('Gagal memuat katalog buku:', err);
  }
}

export function renderBookRows(items) {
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

    const stockBadge = book.stock_available > 0
      ? `<span class="px-3 py-1 rounded-full bg-emerald-50 border border-emerald-200 text-emerald-700 font-bold text-xs inline-flex items-center">${book.stock_available} Tersedia</span>`
      : `<span class="px-3 py-1 rounded-full bg-rose-50 border border-rose-200 text-rose-700 font-bold text-xs inline-flex items-center">0 Tersedia</span>`;

    return `
      <tr data-id="${book.id}" class="hover:bg-gray-50/70 transition-colors">
        <td class="py-4 px-4 text-center font-bold text-gray-400">${num}</td>
        <td class="py-4 px-4 text-center">
          <img src="${escapeHtml(coverSrc)}" alt="Cover" class="w-10 h-12 object-cover rounded-md shadow-xs border border-gray-200 mx-auto" onerror="this.onerror=null; this.src='/static/images/default-book.png';">
        </td>
        <td class="py-4 px-4">
          <div class="font-bold text-gray-900 text-sm">${escapeHtml(book.title)}</div>
          <div class="text-xs text-gray-500 mt-0.5 flex items-center gap-1">
            <span class="material-symbols-outlined text-[14px]">person</span> ${escapeHtml(book.author)}
          </div>
        </td>
        <td class="py-4 px-4 text-center">
          <span class="px-3 py-1 rounded-md bg-gray-100 text-gray-800 font-mono text-xs font-semibold">${escapeHtml(ddcText)}</span>
        </td>
        <td class="py-4 px-4">
          <div class="text-xs"><strong class="text-gray-900 font-bold">Ed:</strong> ${escapeHtml(editionText)}</div>
          <div class="text-xs text-gray-500 mt-0.5">${escapeHtml(publisherText)}</div>
        </td>
        <td class="py-4 px-4">
          <div class="text-xs font-bold text-amber-800">${escapeHtml(catName)}</div>
          <div class="text-[11px] text-gray-400 font-mono mt-0.5">ISBN: ${escapeHtml(isbnText)}</div>
        </td>
        <td class="py-4 px-4 text-center">
          ${stockBadge}
        </td>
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

export function filterBooksByCategory(category, btnEl) {
  state.currentBookCategory = category;
  document.querySelectorAll('#book-category-filters .cat-pill').forEach((pill) => {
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

export function openEditBookModal(bookId) {
  state.currentEditingBookId = bookId;
  const book = state.cachedBooks.find((b) => b.id === bookId);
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

async function uploadBookCoverIfSelected(fileInputId, fallbackUrl) {
  const fileInput = document.getElementById(fileInputId);
  if (!fileInput || !fileInput.files || !fileInput.files[0]) return fallbackUrl;

  const formData = new FormData();
  formData.append('cover', fileInput.files[0]);
  try {
    const { ok, data: upJson } = await apiRequest('/api/v1/books/upload-cover', {
      method: 'POST',
      body: formData,
    });
    if (ok && upJson?.status === 'success' && upJson.cover_url) {
      return upJson.cover_url;
    }
  } catch (e) {
    console.warn('Gagal mengunggah berkas cover:', e);
  }
  return fallbackUrl;
}

export async function saveEditedBook() {
  if (!state.currentEditingBookId) return;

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
  const coverUrl = await uploadBookCoverIfSelected('editBookCoverFile', document.getElementById('editBookCoverUrl').value);

  const editingBook = state.cachedBooks.find((b) => b.id === state.currentEditingBookId);
  const oldTotal = editingBook ? (editingBook.stock_total || 1) : stock;
  const oldAvail = editingBook ? (editingBook.stock_available != null ? editingBook.stock_available : oldTotal) : stock;
  const currentlyBorrowed = Math.max(0, oldTotal - oldAvail);
  const newAvailable = Math.max(0, Math.min(stock, stock - currentlyBorrowed));

  try {
    const { ok, data: json } = await apiRequest(`/api/v1/books/${state.currentEditingBookId}`, {
      method: 'PUT',
      body: {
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
      },
    });

    if (ok && json?.status === 'success') {
      toggleModal('modalEditBuku', false);
      showToast('Perubahan data buku fisik berhasil diperbarui di database.');
      fetchBooks(state.currentBookCategory);
      fetchDashboardMetrics();
    } else {
      showToast(json?.message || 'Gagal menyimpan perubahan.', 'error');
    }
  } catch {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

export function openAddBookModal() {
  const form = document.querySelector('#modalTambahBuku form');
  if (form) form.reset();
  toggleModal('modalTambahBuku', true);
}

export async function submitNewBook() {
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
  const coverUrl = await uploadBookCoverIfSelected('addBookCoverFile', '/assets/images/default-book.png');

  try {
    const { ok, data: json } = await apiRequest('/api/v1/books', {
      method: 'POST',
      body: {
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
      },
    });

    if (ok && json?.status === 'success') {
      toggleModal('modalTambahBuku', false);
      showToast('Buku baru berhasil ditambahkan ke katalog inventaris.');
      fetchBooks(state.currentBookCategory);
      fetchDashboardMetrics();
    } else {
      showToast(json?.message || 'Gagal menambahkan buku baru.', 'error');
    }
  } catch {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

let pendingDeleteBookId = null;

export function deleteBookRow(bookId) {
  const book = state.cachedBooks.find((b) => b.id === bookId);
  pendingDeleteBookId = bookId;

  const titleEl = document.getElementById('deleteBookTitle');
  const metaEl = document.getElementById('deleteBookMeta');
  if (titleEl) titleEl.textContent = book ? book.title : `Buku #${bookId}`;
  if (metaEl) {
    const author = book?.author || '-';
    const ddc = book?.ddc_code || '-';
    const stock = book?.stock_available ?? 0;
    metaEl.textContent = `Pengarang: ${author} • Call Number: ${ddc} • Stok Tersedia: ${stock}`;
  }

  toggleModal('modalHapusBuku', true);
}

export async function confirmDeleteBook() {
  if (!pendingDeleteBookId) return;
  const bookId = pendingDeleteBookId;

  const btn = document.getElementById('confirmDeleteBookBtn');
  if (btn) btn.disabled = true;

  try {
    const { ok, data: json } = await apiRequest(`/api/v1/books/${bookId}`, { method: 'DELETE' });
    if (ok && json?.status === 'success') {
      toggleModal('modalHapusBuku', false);
      pendingDeleteBookId = null;
      showToast('Buku berhasil dihapus dari database katalog.');
      fetchBooks(state.currentBookCategory);
      fetchDashboardMetrics();
    } else {
      showToast(json?.message || 'Gagal menghapus buku.', 'error');
    }
  } catch {
    showToast('Terjadi kesalahan jaringan.', 'error');
  } finally {
    if (btn) btn.disabled = false;
  }
}

