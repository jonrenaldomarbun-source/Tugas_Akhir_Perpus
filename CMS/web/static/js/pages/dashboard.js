import { apiRequest } from '../core/api.js';

export async function fetchDashboardMetrics() {
  try {
    const { ok, data: json } = await apiRequest('/api/v1/dashboard/metrics');
    if (!ok || json?.status !== 'success') return;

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
    if (overdueBadgeEl && data.overdue_count !== undefined) {
      overdueBadgeEl.textContent = data.overdue_count > 0 ? `${data.overdue_count} Lewat 21 Hari` : 'Tertib Sirkulasi';
    }
    if (ikpBadgeEl && data.ikp_reviews_count !== undefined) {
      ikpBadgeEl.textContent = `${data.ikp_reviews_count} Rating Masuk`;
    }
    if (rekapMonthEl && data.current_month) rekapMonthEl.textContent = data.current_month;
  } catch (err) {
    console.error('Gagal mengambil metrik dashboard:', err);
  }
}

