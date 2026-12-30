import { apiFetch } from './api.js';
import { currentUser } from './session.js';

const LINKS = [{ href: '/', label: 'Acasă' }];
const GUEST_LINKS = [{ href: '/login', label: 'Autentificare' }, { href: '/register', label: 'Cont nou' }];

function createElement(tag, className, text = '') {
  const element = document.createElement(tag);
  element.className = className;
  element.textContent = text;
  return element;
}

function createLink({ href, label }) {
  const link = createElement('a', 'nav-link', label);
  link.href = href;
  if(href === location.pathname) {
    link.classList.add('active');
    link.setAttribute('aria-current', 'page');
  }
  return link;
}

function createLogoutButton() {
  const button = createElement('button', 'btn btn-outline-light btn-sm', 'Deconectare');
  button.type = 'button';
  button.addEventListener('click', async () => {
    button.disabled = true;
    try {
      await apiFetch('/auth/logout', { method: 'POST' });
      location.assign('/');
    } catch {
      button.disabled = false;
      button.textContent = 'Încearcă din nou';
    }
  });
  return button;
}

function createAccountItems(user) {
  if(!user) return GUEST_LINKS.map(createLink);
  return [createElement('span', 'navbar-text text-truncate', user.name), createLogoutButton()];
}

function createNav(account) {
  const brand = createElement('a', 'navbar-brand', 'VulnBoard');
  brand.href = '/';
  const links = createElement('div', 'navbar-nav me-auto');
  links.append(...LINKS.map(createLink));

  const container = createElement('div', 'container flex-wrap');
  container.append(brand, links, account);
  const nav = createElement('nav', 'navbar navbar-expand navbar-dark bg-dark');
  nav.setAttribute('aria-label', 'Meniu principal');
  nav.append(container);
  return nav;
}

async function showAccount(account) {
  try {
    account.append(...createAccountItems(await currentUser()));
  } catch {
    account.append(createElement('span', 'navbar-text', 'Cont indisponibil'));
  }
}

const account = createElement('div', 'navbar-nav account-nav');
document.querySelector('#site-header').append(createNav(account));
showAccount(account);
addEventListener('pageshow', event => {
  if(event.persisted) location.reload();
});
