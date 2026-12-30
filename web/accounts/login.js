import { apiFetch } from '../shared/api.js';
import { handleForm } from '../shared/form.js';
import { nextPage, skipIfLoggedIn } from './redirect.js';
import { validateLogin } from './validation.js';

async function submit({ email, password }) {
  await apiFetch('/auth/login', { method: 'POST', body: { email, password } });
  location.replace(nextPage());
}

handleForm(document.querySelector('#login-form'), { validate: validateLogin, submit });
document.querySelector('#register-link').search = location.search;
document.querySelector('#created-message').hidden = !new URLSearchParams(location.search).has('created');
skipIfLoggedIn();
