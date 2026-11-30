import { apiRequest } from './api.js';
import { state } from './state.js';
import { navigateTo, loadInitialData } from './router.js';
import { toggleModal } from '../components/modal.js';
import { showToast } from '../components/toast.js';

export async function checkAuthSession() {
  try {
    const { ok, data } = await apiRequest('/api/v1/auth/me');

    if (ok && data?.status === 'success' && (data.data.role === 'admin' || data.data.role === 'librarian')) {
      state.currentUser = data.data;
      updateUserProfileHeader(state.currentUser);
      showAppShell();
      loadInitialData();
      return;
    }
    showLoginScreen();
  } catch (err) {
    console.warn('Gagal memverifikasi sesi, menampilkan layar login:', err);
    showLoginScreen();
  }
}

export function updateUserProfileHeader(user) {
  const nameEl = document.getElementById('headerAdminName');
  const nipEl = document.getElementById('headerAdminNip');
  if (nameEl) nameEl.textContent = user.name || 'Pustakawan Admin';
  if (nipEl) nipEl.textContent = 'NIP. ' + (user.nip_ktp || '19880412 201101 1 003');
}

export function showLoginScreen() {
  const login = document.getElementById('login-screen');
  const app = document.getElementById('app-shell');
  if (login) {
    login.classList.remove('hidden');
    login.classList.add('flex');
  }
  if (app) app.classList.add('hidden');
}

export function showAppShell() {
  const login = document.getElementById('login-screen');
  const app = document.getElementById('app-shell');
  if (login) {
    login.classList.add('hidden');
    login.classList.remove('flex');
  }
  if (app) app.classList.remove('hidden');
}

export async function handleLogin() {
  const usernameInput = document.getElementById('usernameInput');
  const passwordInput = document.getElementById('passwordInput');
  const submitBtn = document.getElementById('loginSubmitBtn');

  if (!usernameInput || !passwordInput) return;

  const identity = usernameInput.value.trim();
  const password = passwordInput.value;

  if (!identity || !password) {
    showToast('Mohon isi Username/NIP dan Kata Sandi.', 'error');
    return;
  }

  const origText = submitBtn ? submitBtn.innerHTML : '';
  if (submitBtn) {
    submitBtn.disabled = true;
    submitBtn.innerHTML = `
      <svg class="animate-spin -ml-1 mr-2 h-4 w-4 text-white" fill="none" viewBox="0 0 24 24">
        <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4"></circle>
        <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
      </svg> Memverifikasi...
    `;
  }

  try {
    const { ok, data: result } = await apiRequest('/api/v1/auth/login', {
      method: 'POST',
      body: { identity, password },
    });

    if (ok && result?.status === 'success') {
      state.currentUser = result.user;
      updateUserProfileHeader(state.currentUser);
      showAppShell();
      navigateTo('dashboard');
      loadInitialData();
      showToast(result.message || 'Selamat datang kembali, Pustakawan Admin.');
    } else {
      showToast(result?.message || 'Kredensial tidak valid.', 'error');
    }
  } catch {
    showToast('Gagal terhubung ke server backend.', 'error');
  } finally {
    if (submitBtn) {
      submitBtn.disabled = false;
      submitBtn.innerHTML = origText;
    }
  }
}

export function confirmLogout() {
  toggleModal('modalConfirmLogout', true);
}

export async function executeLogout() {
  toggleModal('modalConfirmLogout', false);
  await logoutSystem();
}

export async function logoutSystem() {
  try {
    await apiRequest('/api/v1/auth/logout', { method: 'POST' });
  } catch (err) {
    console.error('Logout error:', err);
  }
  state.currentUser = null;
  showLoginScreen();
  showToast('Sesi kerja admin telah diakhiri secara aman.');
}

export async function submitChangePassword(form) {
  const oldPassword = form.old_password.value;
  const newPassword = form.new_password.value;

  if (newPassword.length < 6) {
    showToast('Kata sandi baru minimal 6 karakter.', 'error');
    return;
  }

  try {
    const { ok, data: result } = await apiRequest('/api/v1/auth/change-password', {
      method: 'POST',
      body: { old_password: oldPassword, new_password: newPassword },
    });

    if (ok && result?.status === 'success') {
      form.reset();
      toggleModal('passwordModal', false);
      showToast('Kata sandi kedinasan berhasil diperbarui.');
    } else {
      showToast(result?.message || 'Gagal mengubah kata sandi.', 'error');
    }
  } catch {
    showToast('Terjadi kesalahan jaringan.', 'error');
  }
}

