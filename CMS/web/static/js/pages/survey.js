import { apiRequest } from '../core/api.js';
import { escapeHtml, formatDateTime } from '../core/utils.js';
import { toggleModal } from '../components/modal.js';
import { showToast } from '../components/toast.js';
import { fetchDashboardMetrics } from './dashboard.js';

const EMOJI_MAP = {
  1: { emoji: '😡', label: 'Sangat Buruk', color: 'text-red-500' },
  2: { emoji: '😟', label: 'Buruk', color: 'text-orange-500' },
  3: { emoji: '😐', label: 'Cukup', color: 'text-amber-500' },
  4: { emoji: '🙂', label: 'Baik', color: 'text-blue-500' },
  5: { emoji: '🤩', label: 'Sangat Baik', color: 'text-emerald-500' },
};

export async function fetchSurveys() {
  const tbody = document.getElementById('rating-table-body');
  if (!tbody) return;

  try {
    const { ok, data: json } = await apiRequest('/api/v1/surveys');
    if (!ok || json?.status !== 'success') return;

    const stats = json.stats;
    const items = json.data;

    const avgScoreEl = document.getElementById('avg-rating-score');
    const avgCountEl = document.getElementById('avg-rating-count');
    if (avgScoreEl) avgScoreEl.textContent = stats.avg_score.toFixed(1);
    if (avgCountEl) avgCountEl.textContent = `RATA-RATA KEPUASAN (${stats.total} RATING)`;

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

export function renderSurveyRows(items) {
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

export async function deleteSingleRating(id) {
  if (!confirm('Apakah Anda yakin ingin menghapus rating ulasan ini?')) return;

  try {
    const { ok, data: json } = await apiRequest(`/api/v1/surveys/${id}`, { method: 'DELETE' });
    if (ok && json?.status === 'success') {
      showToast(json.message);
      fetchSurveys();
      fetchDashboardMetrics();
    } else {
      showToast(json?.message || 'Gagal menghapus rating.', 'error');
    }
  } catch {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

export async function deleteAllRatings() {
  if (!confirm('PERINGATAN: Apakah Anda yakin ingin menghapus SELURUH riwayat rating kepuasan pemustaka?')) return;

  try {
    const { ok, data: json } = await apiRequest('/api/v1/surveys', { method: 'DELETE' });
    if (ok && json?.status === 'success') {
      showToast(json.message);
      fetchSurveys();
      fetchDashboardMetrics();
    } else {
      showToast(json?.message || 'Gagal membersihkan survei.', 'error');
    }
  } catch {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

export function openAddSurveyModal() {
  const form = document.querySelector('#modalTambahSurvei form');
  if (form) form.reset();
  toggleModal('modalTambahSurvei', true);
}

export async function submitNewSurvey(form) {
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
    const { ok, data: json } = await apiRequest('/api/v1/surveys', {
      method: 'POST',
      body: {
        visitor_name: visitorName,
        visitor_type: visitorType,
        rating_emoji: rating,
        feedback_text: feedback,
      },
    });
    if (ok && json?.status === 'success') {
      showToast('Ulasan survei pemustaka berhasil dicatat ke database.');
      form.reset();
      toggleModal('modalTambahSurvei', false);
      fetchSurveys();
      fetchDashboardMetrics();
    } else {
      showToast(json?.message || 'Gagal menyimpan ulasan.', 'error');
    }
  } catch {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

export function exportSurveyCSV() {
  showToast('Mengunduh Riwayat_Rating_Kepuasan.csv...');
  window.open('/api/v1/surveys/export?format=csv', '_blank');
}

