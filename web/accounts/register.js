import { apiFetch } from '../shared/api.js';
import { handleForm } from '../shared/form.js';
import { skipIfLoggedIn } from './redirect.js';
import { validateRegister } from './validation.js';

async function submit({ name, email, password }) {
  try {
    await apiFetch('/auth/register', { method: 'POST', body: { name, email, password } });
  } catch(error) {
    if(error.code === 'EMAIL_TAKEN') error.fields = { email: error.message };
    throw error;
  }
  const query = new URLSearchParams(location.search);
  query.set('created', '1');
  location.replace(`/login?${query}`);
}

handleForm(document.querySelector('#register-form'), { validate: validateRegister, submit });
document.querySelector('#login-link').search = location.search;
skipIfLoggedIn();
