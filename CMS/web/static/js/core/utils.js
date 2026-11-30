/**
 * General UI, formatting, and table filtering helpers.
 */
export function filterCurrentTable(query) {
  const q = query.toLowerCase();
  const activeSection = document.querySelector('.view-section:not(.hidden)');
  if (!activeSection) return;

  const rows = activeSection.querySelectorAll('tbody tr');
  rows.forEach((row) => {
    row.style.display = row.textContent.toLowerCase().includes(q) ? '' : 'none';
  });
}

export function togglePasswordVisibility() {
  const pwdInput = document.getElementById('passwordInput');
  const eyeIcon = document.getElementById('pwdEyeIcon');
  if (!pwdInput || !eyeIcon) return;
  pwdInput.type = pwdInput.type === 'password' ? 'text' : 'password';
  eyeIcon.textContent = pwdInput.type === 'password' ? 'visibility' : 'visibility_off';
}

export function escapeHtml(str) {
  if (!str) return '';
  return str
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;');
}

const ID_MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun', 'Jul', 'Ags', 'Sep', 'Okt', 'Nov', 'Des'];

export function formatDate(d) {
  if (!d || isNaN(d.getTime())) return '-';
  const day = String(d.getDate()).padStart(2, '0');
  const month = ID_MONTHS[d.getMonth()];
  const year = d.getFullYear();
  return `${day} ${month} ${year}`;
}

export function formatDateTime(d) {
  if (!d || isNaN(d.getTime())) return '-';
  const day = String(d.getDate()).padStart(2, '0');
  const month = ID_MONTHS[d.getMonth()];
  const year = d.getFullYear();
  const hours = String(d.getHours()).padStart(2, '0');
  const mins = String(d.getMinutes()).padStart(2, '0');
  return `${day} ${month} ${year}, ${hours}:${mins} WIB`;
}

