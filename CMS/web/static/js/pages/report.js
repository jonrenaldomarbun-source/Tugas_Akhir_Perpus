import { apiRequest } from '../core/api.js';
import { escapeHtml, formatDateTime } from '../core/utils.js';
import { showToast } from '../components/toast.js';
import { exportAttendanceExcel } from './attendance.js';
import { exportBookingExcel } from './booking.js';
import { exportSurveyCSV } from './survey.js';

export function exportBundleData() {
  showToast('Menyiapkan Berkas Excel 5-Sheet Terpadu Semua Modul...');
  window.open('/api/v1/reports/bundle', '_blank');
}

export function exportVisitExcel() {
  showToast('Mengunduh Laporan_Jadwal_Kunjungan.xlsx...');
  window.open('/api/v1/visits/export', '_blank');
}

export function exportModuleReport(module, format) {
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

export async function fetchArchives() {
  const tbody = document.getElementById('arsip-bulanan-tbody');
  if (!tbody) return;

  try {
    const { ok, data: json } = await apiRequest('/api/v1/archives');
    if (!ok || json?.status !== 'success') return;

    renderArchiveRows(json.data);
  } catch (err) {
    console.error('Gagal mengambil data arsip bulanan:', err);
  }
}

export function renderArchiveRows(items) {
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

export function exportArchive(id) {
  showToast('Mengunduh Berkas Rekapitulasi Arsip Bulanan...');
  window.open(`/api/v1/archives/${id}/export`, '_blank');
}

export async function deleteArchiveRow(id) {
  if (!confirm('Apakah Anda yakin ingin menghapus catatan arsip bulanan ini?')) return;

  try {
    const { ok, data: json } = await apiRequest(`/api/v1/archives/${id}`, { method: 'DELETE' });
    if (ok && json?.status === 'success') {
      showToast(json.message);
      fetchArchives();
    } else {
      showToast(json?.message || 'Gagal menghapus arsip.', 'error');
    }
  } catch {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

export async function triggerGenerateArchive() {
  showToast('Memproses rekapitulasi arsip bulanan dari database...');
  try {
    const { ok, data: json } = await apiRequest('/api/v1/archives/generate', { method: 'POST' });
    if (ok && json?.status === 'success') {
      showToast(json.message);
      fetchArchives();
    } else {
      showToast(json?.message || 'Gagal membuat arsip bulanan.', 'error');
    }
  } catch {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

