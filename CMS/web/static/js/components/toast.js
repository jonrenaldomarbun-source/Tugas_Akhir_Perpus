/**
 * Toast notification helper.
 */
export function showToast(message, type = 'success') {
  const toast = document.getElementById('toast');
  const toastMsg = document.getElementById('toast-msg');
  const toastIcon = document.getElementById('toast-icon');

  if (!toast || !toastMsg) return;

  toastMsg.textContent = message;
  if (toastIcon) {
    if (type === 'error') {
      toastIcon.textContent = 'error';
      toastIcon.className = 'material-symbols-outlined text-rose-500 text-[18px]';
    } else {
      toastIcon.textContent = 'check_circle';
      toastIcon.className = 'material-symbols-outlined text-[#22C55E] text-[18px]';
    }
  }

  toast.classList.remove('hidden');
  toast.classList.add('flex');

  setTimeout(() => {
    toast.classList.add('hidden');
    toast.classList.remove('flex');
  }, 3400);
}

