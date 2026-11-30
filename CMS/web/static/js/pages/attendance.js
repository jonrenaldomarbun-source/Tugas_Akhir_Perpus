import { apiRequest } from '../core/api.js';
import { escapeHtml } from '../core/utils.js';
import { toggleModal } from '../components/modal.js';
import { showToast } from '../components/toast.js';
import { fetchDashboardMetrics } from './dashboard.js';

export async function fetchAttendances(query = '', userType = 'all') {
  const tbody = document.getElementById('attendance-table-body');
  if (!tbody) return;

  try {
    let url = '/api/v1/attendances?limit=100';
    if (query) url += `&search=${encodeURIComponent(query)}`;
    if (userType && userType !== 'all') url += `&user_type=${encodeURIComponent(userType)}`;

    const { ok, data: json } = await apiRequest(url);
    if (!ok || json?.status !== 'success') return;

    renderAttendanceRows(json.data);
  } catch (err) {
    console.error('Gagal memuat riwayat presensi:', err);
  }
}

export function openAddAttendanceModal() {
  const form = document.querySelector('#modalTambahPresensi form');
  if (form) form.reset();
  toggleModal('modalTambahPresensi', true);
}

export async function submitNewAttendance(form) {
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
    const { ok, data: json } = await apiRequest('/api/v1/attendances', {
      method: 'POST',
      body: {
        visitor_name: visitorName,
        visitor_type: visitorType,
        nip_nik: nipNik,
        institution: institution,
        verification_method: verificationMethod,
        gate_location: gateLocation,
      },
    });
    if (ok && json?.status === 'success') {
      showToast('Presensi kehadiran pemustaka berhasil dicatat ke database.');
      form.reset();
      toggleModal('modalTambahPresensi', false);
      fetchAttendances();
      fetchDashboardMetrics();
    } else {
      showToast(json?.message || 'Gagal menyimpan presensi.', 'error');
    }
  } catch {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

export async function deleteAttendanceRow(id) {
  if (!confirm('Hapus catatan presensi kunjungan ini dari database?')) return;
  try {
    const { ok, data: json } = await apiRequest(`/api/v1/attendances/${id}`, { method: 'DELETE' });
    if (ok && json?.status === 'success') {
      showToast(json.message || 'Catatan presensi berhasil dihapus.');
      fetchAttendances();
      fetchDashboardMetrics();
    } else {
      showToast(json?.message || 'Gagal menghapus presensi.', 'error');
    }
  } catch {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

export function renderAttendanceRows(items) {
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

export function exportAttendanceExcel() {
  showToast('Menyiapkan berkas Excel rekapitulasi daftar hadir...');
  window.open('/api/v1/attendances/export', '_blank');
}

