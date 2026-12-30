import { ApiError } from './api.js';

const UNEXPECTED_MESSAGE = 'A apărut o eroare. Încearcă din nou.';

function showFieldError(form, name, message) {
  const field = form.elements[name];
  const feedback = form.querySelector(`[data-error-for="${name}"]`);
  if(!field || !feedback) return;
  field.classList.add('is-invalid');
  field.setAttribute('aria-invalid', 'true');
  feedback.textContent = message;
}

function showFormError(form, message) {
  const alert = form.querySelector('[data-form-error]');
  alert.textContent = message;
  alert.hidden = false;
}

function clearErrors(form) {
  form.querySelector('[data-form-error]').hidden = true;
  for(const field of form.querySelectorAll('.is-invalid')) {
    field.classList.remove('is-invalid');
    field.removeAttribute('aria-invalid');
  }
}

function showErrors(form, fields, message) {
  for(const [name, text] of Object.entries(fields)) showFieldError(form, name, text);
  const invalid = form.querySelector('.is-invalid');
  if(invalid) invalid.focus();
  else showFormError(form, message);
}

function showRequestError(form, error) {
  if(error instanceof ApiError) showErrors(form, error.fields, error.message);
  else showFormError(form, UNEXPECTED_MESSAGE);
}

function enable(button) {
  button.disabled = false;
  if(document.activeElement === document.body) button.focus();
}

export function handleForm(form, { validate, submit }) {
  const button = form.querySelector('[type="submit"]');
  form.addEventListener('submit', async event => {
    event.preventDefault();
    if(button.disabled) return;
    clearErrors(form);
    const values = Object.fromEntries(new FormData(form));
    const fields = validate(values);
    if(Object.keys(fields).length > 0) {
      showErrors(form, fields);
      return;
    }

    button.disabled = true;
    try {
      await submit(values);
    } catch(error) {
      showRequestError(form, error);
      enable(button);
    }
  });
  button.disabled = false;
}
