const MIN_NAME_LENGTH = 2;
const MAX_NAME_LENGTH = 100;
const MAX_EMAIL_LENGTH = 254;
const MIN_PASSWORD_LENGTH = 8;
const MAX_PASSWORD_BYTES = 72;
const EMAIL_PATTERN = /^[a-z0-9.!#$%&'*+/=?^_{|}~-]+@[a-z0-9-]+(\.[a-z0-9-]+)+$/i;
const INVISIBLE_PATTERN = /[\p{Cc}\p{Cf}]/u;
const REQUIRED_MESSAGE = 'Câmpul este obligatoriu.';

function checkName(name) {
  const length = [...name].length;
  if(length === 0) return REQUIRED_MESSAGE;
  if(length < MIN_NAME_LENGTH || length > MAX_NAME_LENGTH) {
    return `Numele trebuie să aibă între ${MIN_NAME_LENGTH} și ${MAX_NAME_LENGTH} de caractere.`;
  }
  return INVISIBLE_PATTERN.test(name) ? 'Numele conține caractere nepermise.' : '';
}

function checkEmail(email) {
  if(email === '') return REQUIRED_MESSAGE;
  return email.length <= MAX_EMAIL_LENGTH && EMAIL_PATTERN.test(email) ? '' : 'Adresa de email nu este validă.';
}

function checkPassword(password) {
  if(password === '') return REQUIRED_MESSAGE;
  if([...password].length < MIN_PASSWORD_LENGTH) return `Parola trebuie să aibă minimum ${MIN_PASSWORD_LENGTH} caractere.`;
  if(new TextEncoder().encode(password).length > MAX_PASSWORD_BYTES) {
    return `Parola poate avea maximum ${MAX_PASSWORD_BYTES} de octeți; diacriticele ocupă câte doi.`;
  }
  return '';
}

function checkConfirmation(password, confirmation) {
  if(confirmation === '') return REQUIRED_MESSAGE;
  return password === confirmation ? '' : 'Parolele nu coincid.';
}

function keepErrors(messages) {
  return Object.fromEntries(Object.entries(messages).filter(([, message]) => message !== ''));
}

export function validateRegister({ name, email, password, confirmation }) {
  return keepErrors({
    name: checkName(name.trim()),
    email: checkEmail(email.trim()),
    password: checkPassword(password),
    confirmation: checkConfirmation(password, confirmation)
  });
}

export function validateLogin({ email, password }) {
  return keepErrors({
    email: checkEmail(email.trim()),
    password: password === '' ? REQUIRED_MESSAGE : ''
  });
}
