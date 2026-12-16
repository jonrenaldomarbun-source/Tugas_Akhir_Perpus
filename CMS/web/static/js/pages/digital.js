import { apiRequest } from '../core/api.js';
import { state } from '../core/state.js';
import { escapeHtml } from '../core/utils.js';
import { toggleModal } from '../components/modal.js';
import { showToast } from '../components/toast.js';

export async function fetchDigitalCollections() {
  const tbody = document.getElementById('digital-table-body');
  if (!tbody) return;

  try {
    const { ok, data: json } = await apiRequest('/api/v1/collections');
    if (!ok || json?.status !== 'success') return;

    state.cachedDigitals = json.data || [];
    renderDigitalRows(state.cachedDigitals);
  } catch (err) {
    console.error('Gagal memuat koleksi PDF:', err);
  }
}

export function renderDigitalRows(items) {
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
            <button onclick="openEditDigitalModal(${doc.id})" class="w-8 h-8 rounded-full bg-blue-50 hover:bg-blue-100 text-blue-600 inline-flex items-center justify-center transition-all" title="Edit Dokumen">
              <span class="material-symbols-outlined text-[16px]">edit_square</span>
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

export function openAddDigitalModal() {
  const form = document.querySelector('#modalTambahKoleksiDigital form');
  if (form) form.reset();
  toggleModal('modalTambahKoleksiDigital', true);
}

export async function submitNewDigitalDoc(form) {
  const title = form.title.value.trim();
  if (!title) {
    showToast('Judul dokumen digital wajib diisi.', 'error');
    return;
  }

  const formData = new FormData(form);

  try {
    const { ok, data: json } = await apiRequest('/api/v1/collections', {
      method: 'POST',
      body: formData,
    });
    if (ok && json?.status === 'success') {
      showToast(json.message || 'Naskah digital berhasil disimpan ke database.');
      form.reset();
      toggleModal('modalTambahKoleksiDigital', false);
      fetchDigitalCollections();
    } else {
      showToast(json?.message || 'Gagal menyimpan naskah digital.', 'error');
    }
  } catch {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

export async function deleteDigitalDoc(id) {
  if (!confirm('Apakah Anda yakin ingin menghapus dokumen digital ini secara permanen dari database?')) return;
  try {
    const { ok, data: json } = await apiRequest(`/api/v1/collections/${id}`, { method: 'DELETE' });
    if (ok && json?.status === 'success') {
      showToast(json.message || 'Dokumen digital berhasil dihapus.');
      fetchDigitalCollections();
    } else {
      showToast(json?.message || 'Gagal menghapus dokumen digital.', 'error');
    }
  } catch {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

export function openEditDigitalModal(id) {
  const doc = (state.cachedDigitals || []).find((item) => item.id === id);
  if (!doc) {
    showToast('Data dokumen tidak ditemukan.', 'error');
    return;
  }

  state.currentEditingDigitalId = id;

  document.getElementById('editDigitalTitle').value = doc.title || '';
  document.getElementById('editDigitalRegNumber').value = doc.reg_number || '';
  document.getElementById('editDigitalAuthor').value = doc.author || '';
  document.getElementById('editDigitalPageCount').value = doc.page_count || 1;
  document.getElementById('editDigitalSynopsis').value = doc.synopsis || '';

  const catSelect = document.getElementById('editDigitalCategory');
  if (catSelect) {
    const catName = doc.category ? doc.category.name : '';
    if (catName.includes('Hukum')) catSelect.value = 'Hukum';
    else if (catName.includes('Teknologi')) catSelect.value = 'Teknologi Informasi';
    else if (catName.includes('Manajemen')) catSelect.value = 'Manajemen';
    else if (catName.includes('Publik')) catSelect.value = 'Publik';
    else catSelect.value = 'Audit Keuangan';
  }

  const currentFileEl = document.getElementById('editDigitalCurrentFile');
  if (currentFileEl) {
    const filePath = doc.file_path || '-';
    const fileName = filePath.split('/').pop() || filePath;
    currentFileEl.textContent = fileName;
    currentFileEl.title = filePath;
  }

  const fileInput = document.getElementById('editDigitalPdfFile');
  if (fileInput) fileInput.value = '';

  toggleModal('modalEditKoleksiDigital', true);
}

export async function submitEditDigitalDoc(form) {
  const id = state.currentEditingDigitalId;
  if (!id) return;

  const title = form.title.value.trim();
  if (!title) {
    showToast('Judul dokumen digital wajib diisi.', 'error');
    return;
  }

  const formData = new FormData(form);

  try {
    const { ok, data: json } = await apiRequest(`/api/v1/collections/${id}`, {
      method: 'PUT',
      body: formData,
    });
    if (ok && json?.status === 'success') {
      showToast(json.message || 'Dokumen digital berhasil diperbarui.');
      form.reset();
      state.currentEditingDigitalId = null;
      toggleModal('modalEditKoleksiDigital', false);
      fetchDigitalCollections();
    } else {
      showToast(json?.message || 'Gagal memperbarui dokumen digital.', 'error');
    }
  } catch {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

export function closePdfViewerModal() {
  const frame = document.getElementById('pdfViewerFrame');
  if (frame) frame.src = '';
  toggleModal('modalBacaPDF', false);
}

export async function readSecurePDF(id) {
  try {
    const { ok, data: json } = await apiRequest(`/api/v1/collections/${id}/view`);
    if (!ok || json?.status !== 'success' || !json?.data) {
      showToast(json?.message || 'Gagal memuat dokumen PDF.', 'error');
      return;
    }

    const doc = json.data;
    const watermarkText = json.security?.watermark_text || 'DILINDUNGI HAK CIPTA BPK RI';
    const fileAvailable = Boolean(json.file_available && doc.file_path);

    const titleEl = document.getElementById('pdfViewerTitle');
    const metaEl = document.getElementById('pdfViewerMeta');
    const watermarkEl = document.getElementById('pdfViewerWatermark');
    const openNewTabEl = document.getElementById('pdfViewerOpenNewTab');
    const frameWrapper = document.getElementById('pdfViewerFrameWrapper');
    const frame = document.getElementById('pdfViewerFrame');
    const unavailableEl = document.getElementById('pdfViewerUnavailable');
    const missingPathEl = document.getElementById('pdfViewerMissingPath');
    const editFallbackBtn = document.getElementById('pdfViewerEditFallbackBtn');

    if (titleEl) titleEl.textContent = doc.title || 'Pratinjau Dokumen PDF';
    if (metaEl) {
      const catName = doc.category ? doc.category.name : 'Publik';
      metaEl.textContent = `${doc.reg_number || 'SIKD-BPK'} • ${catName} • ${doc.page_count || 0} Halaman`;
    }
    if (watermarkEl) watermarkEl.textContent = watermarkText;

    if (fileAvailable) {
      if (frameWrapper) frameWrapper.classList.remove('hidden');
      if (unavailableEl) unavailableEl.classList.add('hidden');
      if (frame) frame.src = doc.file_path;
      if (openNewTabEl) {
        openNewTabEl.href = doc.file_path;
        openNewTabEl.classList.remove('hidden');
      }
      showToast(`Membuka PDF Viewer (${doc.title})`);
    } else {
      if (frameWrapper) frameWrapper.classList.add('hidden');
      if (unavailableEl) unavailableEl.classList.remove('hidden');
      if (frame) frame.src = '';
      if (openNewTabEl) {
        openNewTabEl.href = '#';
        openNewTabEl.classList.add('hidden');
      }
      if (missingPathEl) missingPathEl.textContent = doc.file_path || '-';
      if (editFallbackBtn) {
        editFallbackBtn.onclick = () => {
          closePdfViewerModal();
          openEditDigitalModal(doc.id);
        };
      }
    }

    toggleModal('modalBacaPDF', true);
  } catch {
    showToast('Terjadi kesalahan membuka PDF.', 'error');
  }
}

