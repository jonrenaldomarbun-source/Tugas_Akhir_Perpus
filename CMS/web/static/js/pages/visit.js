import { apiRequest } from '../core/api.js';
import { state } from '../core/state.js';
import { escapeHtml, formatDate } from '../core/utils.js';
import { toggleModal } from '../components/modal.js';
import { showToast } from '../components/toast.js';
import { fetchDashboardMetrics } from './dashboard.js';

export async function fetchVisits() {
  const tbody = document.getElementById('kunjungan-table-body');
  if (!tbody) return;

  try {
    const { ok, data: json } = await apiRequest('/api/v1/visits');
    if (!ok || json?.status !== 'success') return;

    state.cachedVisits = json.data || [];
    renderVisitRows(state.cachedVisits);
  } catch (err) {
    console.error('Gagal mengambil jadwal kunjungan:', err);
  }
}

export function renderVisitRows(items) {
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

    let statusBadge = '<span class="px-2.5 py-1 rounded-full bg-amber-100 text-amber-900 font-bold text-[11px]">Menunggu Verifikasi</span>';
    let actionBtn = '';

    const hasLetter = v.visit_letter_path && v.visit_letter_path.trim() !== '';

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

export async function verifyVisit(id) {
  try {
    const { ok, data: json } = await apiRequest(`/api/v1/visits/${id}/confirm`, { method: 'PATCH' });
    if (ok && json?.status === 'success') {
      showToast('Permohonan jadwal kunjungan telah disetujui.');
      fetchVisits();
      fetchDashboardMetrics();
    } else {
      showToast(json?.message || 'Gagal memverifikasi kunjungan.', 'error');
    }
  } catch {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

let currentVisitLetterId = null;

export function viewVisitLetter(id) {
  const v = state.cachedVisits.find((item) => item.id === id);
  if (!v) return;
  currentVisitLetterId = v.id;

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

export function printVisitLetterA4() {
  if (!currentVisitLetterId) return;
  const v = state.cachedVisits.find((item) => item.id === currentVisitLetterId);
  if (v && v.visit_letter_path && v.visit_letter_path.startsWith('data:')) {
    const win = window.open('', '_blank');
    if (win) {
      if (v.visit_letter_path.startsWith('data:application/pdf')) {
        win.document.write(`<iframe src="${v.visit_letter_path}" style="width:100%;height:100vh;border:none;"></iframe>`);
      } else {
        win.document.write(`<img src="${v.visit_letter_path}" style="max-width:100%;height:auto;" />`);
      }
      win.document.close();
      return;
    }
  }
  window.open(`/api/v1/visits/${currentVisitLetterId}/letter?format=html`, '_blank');
}

export async function rejectVisit(id) {
  const reason = prompt('Masukkan alasan penolakan kunjungan:', 'Jadwal ruangan penuh pada waktu yang diajukan');
  if (reason === null) return;

  try {
    const { ok, data: json } = await apiRequest(`/api/v1/visits/${id}/reject`, {
      method: 'PATCH',
      body: { reason },
    });
    if (ok && json?.status === 'success') {
      showToast(json.message);
      fetchVisits();
      fetchDashboardMetrics();
    } else {
      showToast(json?.message || 'Gagal menolak kunjungan.', 'error');
    }
  } catch {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

export async function addVisitRow(form) {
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
    const { ok, data: json } = await apiRequest('/api/v1/visits', {
      method: 'POST',
      body: formData,
    });

    if (ok && json?.status === 'success') {
      showToast('Jadwal kunjungan baru berhasil disimpan ke database.');
      form.reset();
      toggleModal('modal-input-kunjungan', false);
      fetchVisits();
      fetchDashboardMetrics();
    } else {
      showToast(json?.message || 'Gagal menambahkan kunjungan.', 'error');
    }
  } catch {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

export async function deleteVisitRow(id) {
  if (!confirm('Apakah Anda yakin ingin menghapus jadwal permohonan kunjungan ini?')) return;
  try {
    const { ok, data: json } = await apiRequest(`/api/v1/visits/${id}`, { method: 'DELETE' });
    if (ok && json?.status === 'success') {
      showToast(json.message || 'Jadwal kunjungan berhasil dihapus.');
      fetchVisits();
      fetchDashboardMetrics();
    } else {
      showToast(json?.message || 'Gagal menghapus jadwal kunjungan.', 'error');
    }
  } catch {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

