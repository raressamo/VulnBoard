import { apiFetch } from '../shared/api.js';

const status = document.querySelector('#server-status');

try {
  await apiFetch('/health');
  status.className = 'alert alert-success';
  status.textContent = 'Serverul și baza de date funcționează.';
} catch(error) {
  status.className = 'alert alert-danger';
  status.textContent = error.message;
}
