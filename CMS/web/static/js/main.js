/**
 * Portal LION CMS v2.4 • BPK RI Perwakilan Provinsi Lampung
 * Application Entry Point
 */
import {
  checkAuthSession,
  handleLogin,
  confirmLogout,
  executeLogout,
  logoutSystem,
  submitChangePassword,
} from './core/auth.js';
import { navigateTo, toggleMobileSidebar } from './core/router.js';
import { filterCurrentTable, togglePasswordVisibility } from './core/utils.js';
import { toggleModal } from './components/modal.js';
import { showToast } from './components/toast.js';

import {
  fetchAttendances,
  openAddAttendanceModal,
  submitNewAttendance,
  deleteAttendanceRow,
  exportAttendanceExcel,
} from './pages/attendance.js';
import {
  fetchBookings,
  toggleBookingActionMenu,
  closeAllBookingMenus,
  initBookingMenuListener,
  openReminderModal,
  sendReminderDirect,
  filterBookings,
  searchBookingTable,
  toggleReturnStatus,
  sendReturnWarning,
  printBookingReceipt,
  addBookingRow,
  deleteBookingRow,
  deleteAllBookings,
  exportBookingExcel,
  populateBookingBookDropdown,
  syncBookingBookFields,
} from './pages/booking.js';
import {
  fetchVisits,
  verifyVisit,
  viewVisitLetter,
  printVisitLetterA4,
  rejectVisit,
  addVisitRow,
  deleteVisitRow,
} from './pages/visit.js';
import {
  fetchBooks,
  filterBooksByCategory,
  openEditBookModal,
  saveEditedBook,
  openAddBookModal,
  submitNewBook,
  deleteBookRow,
  confirmDeleteBook,
} from './pages/book.js';
import {
  fetchDigitalCollections,
  openAddDigitalModal,
  submitNewDigitalDoc,
  openEditDigitalModal,
  submitEditDigitalDoc,
  deleteDigitalDoc,
  readSecurePDF,
  closePdfViewerModal,
} from './pages/digital.js?v=20261216';
import {
  fetchSurveys,
  deleteSingleRating,
  deleteAllRatings,
  openAddSurveyModal,
  submitNewSurvey,
  exportSurveyCSV,
} from './pages/survey.js';
import {
  exportBundleData,
  exportVisitExcel,
  exportModuleReport,
  fetchArchives,
  exportArchive,
  deleteArchiveRow,
  triggerGenerateArchive,
} from './pages/report.js';

// Ekspos handler ke global scope untuk inline event attributes pada template HTML
Object.assign(window, {
  handleLogin,
  confirmLogout,
  executeLogout,
  logoutSystem,
  submitChangePassword,
  navigateTo,
  toggleMobileSidebar,
  filterCurrentTable,
  togglePasswordVisibility,
  toggleModal,
  showToast,
  fetchAttendances,
  openAddAttendanceModal,
  submitNewAttendance,
  deleteAttendanceRow,
  exportAttendanceExcel,
  fetchBookings,
  toggleBookingActionMenu,
  closeAllBookingMenus,
  openReminderModal,
  sendReminderDirect,
  filterBookings,
  searchBookingTable,
  toggleReturnStatus,
  sendReturnWarning,
  printBookingReceipt,
  addBookingRow,
  deleteBookingRow,
  deleteAllBookings,
  exportBookingExcel,
  populateBookingBookDropdown,
  syncBookingBookFields,
  fetchVisits,
  verifyVisit,
  viewVisitLetter,
  printVisitLetterA4,
  rejectVisit,
  addVisitRow,
  deleteVisitRow,
  fetchBooks,
  filterBooksByCategory,
  openEditBookModal,
  saveEditedBook,
  openAddBookModal,
  submitNewBook,
  deleteBookRow,
  confirmDeleteBook,
  fetchDigitalCollections,
  openAddDigitalModal,
  submitNewDigitalDoc,
  openEditDigitalModal,
  submitEditDigitalDoc,
  deleteDigitalDoc,
  readSecurePDF,
  closePdfViewerModal,
  fetchSurveys,
  deleteSingleRating,
  deleteAllRatings,
  openAddSurveyModal,
  submitNewSurvey,
  exportSurveyCSV,
  exportBundleData,
  exportVisitExcel,
  exportModuleReport,
  fetchArchives,
  exportArchive,
  deleteArchiveRow,
  triggerGenerateArchive,
});

document.addEventListener('DOMContentLoaded', () => {
  initBookingMenuListener();
  checkAuthSession();
});

