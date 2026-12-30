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

function createNav() {
  const brand = createElement('a', 'navbar-brand', 'VulnBoard');
  brand.href = '/';
  const links = createElement('div', 'navbar-nav me-auto');
  links.append(...LINKS.map(createLink));
  const account = createElement('div', 'navbar-nav');
  account.append(...GUEST_LINKS.map(createLink));

  const container = createElement('div', 'container flex-wrap');
  container.append(brand, links, account);
  const nav = createElement('nav', 'navbar navbar-expand navbar-dark bg-dark');
  nav.setAttribute('aria-label', 'Meniu principal');
  nav.append(container);
  return nav;
}

document.querySelector('#site-header').append(createNav());
