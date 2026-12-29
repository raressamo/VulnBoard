const LINKS = [{ href: '/', label: 'Acasă' }];

function createLink({ href, label }) {
  const link = document.createElement('a');
  link.className = 'nav-link';
  link.href = href;
  link.textContent = label;
  if(href === location.pathname) {
    link.classList.add('active');
    link.setAttribute('aria-current', 'page');
  }
  return link;
}

document.querySelector('#nav-links').append(...LINKS.map(createLink));
