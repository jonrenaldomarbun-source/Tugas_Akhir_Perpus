import { apiRequest } from '../core/api.js';
import { escapeHtml } from '../core/utils.js';
import { toggleModal } from '../components/modal.js';
import { showToast } from '../components/toast.js';

export async function fetchDigitalCollections() {
  const tbody = document.getElementById('digital-table-body');
  if (!tbody) return;

  try {
    const { ok, data: json } = await apiRequest('/api/v1/collections');
    if (!ok || json?.status !== 'success') return;

    renderDigitalRows(json.data);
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

export async function readSecurePDF(id) {
  try {
    const { ok, data: json } = await apiRequest(`/api/v1/collections/${id}/view`);
    if (ok && json?.status === 'success') {
      showToast(`Membuka Secure In-App PDF Viewer (Watermark: ${json.security.watermark_text})`);
    } else {
      showToast('Gagal memuat dokumen PDF.', 'error');
    }
  } catch {
    showToast('Terjadi kesalahan membuka PDF.', 'error');
  }
}

