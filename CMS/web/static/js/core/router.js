import { state } from './state.js';
import { filterCurrentTable } from './utils.js';
import { fetchDashboardMetrics } from '../pages/dashboard.js';
import { fetchAttendances } from '../pages/attendance.js';
import { fetchBookings } from '../pages/booking.js';
import { fetchVisits } from '../pages/visit.js';
import { fetchBooks } from '../pages/book.js';
import { fetchDigitalCollections } from '../pages/digital.js';
import { fetchSurveys } from '../pages/survey.js';
import { fetchArchives } from '../pages/report.js';

const ROUTE_HANDLERS = {
  dashboard: () => fetchDashboardMetrics(),
  'daftar-hadir': () => fetchAttendances(),
  'booking-buku': () => fetchBookings(state.currentBookingStatus),
  'jadwal-kunjungan': () => fetchVisits(),
  'katalog-buku': () => fetchBooks(state.currentBookCategory),
  'koleksi-pdf': () => fetchDigitalCollections(),
  'survey-kepuasan': () => fetchSurveys(),
  'pusat-laporan': () => fetchArchives(),
};

export function toggleMobileSidebar(forceOpen) {
  const sidebar = document.getElementById('cms-sidebar');
  const backdrop = document.getElementById('sidebar-backdrop');
  if (!sidebar) return;

  const shouldOpen =
    typeof forceOpen === 'boolean' ? forceOpen : sidebar.classList.contains('-translate-x-full');

  if (shouldOpen) {
    sidebar.classList.remove('-translate-x-full');
    if (backdrop) backdrop.classList.remove('hidden');
  } else {
    sidebar.classList.add('-translate-x-full');
    if (backdrop) backdrop.classList.add('hidden');
  }
}

export function navigateTo(route) {
  toggleMobileSidebar(false);
  document.querySelectorAll('.view-section').forEach((sec) => sec.classList.add('hidden'));
  const target = document.getElementById('view-' + route);
  if (target) target.classList.remove('hidden');

  document.querySelectorAll('#sidebar-nav .nav-item').forEach((btn) => {
    if (btn.dataset.route === route) {
      btn.classList.add('bg-primary', 'text-on-primary', 'font-semibold', 'shadow-sm');
      btn.classList.remove('text-on-surface-variant', 'hover:bg-surface-container-high');
    } else {
      btn.classList.remove('bg-primary', 'text-on-primary', 'font-semibold', 'shadow-sm');
      btn.classList.add('text-on-surface-variant', 'hover:bg-surface-container-high');
    }
  });

  document.querySelectorAll('#horizontal-tabs .tab-item').forEach((tab) => {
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

  const handler = ROUTE_HANDLERS[route];
  if (handler) handler();

  window.scrollTo({ top: 0, behavior: 'smooth' });
}

export function loadInitialData() {
  fetchDashboardMetrics();
  fetchAttendances();
  fetchBookings('all');
  fetchVisits();
  fetchBooks('all');
  fetchDigitalCollections();
  fetchSurveys();
  fetchArchives();
}

