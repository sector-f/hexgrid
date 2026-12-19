const nav = document.querySelector('.generator-nav');
const dropdowns = nav.querySelectorAll('.nav-dropdown');

function openDropdown(dropdown) {
  closeAll();
  const button = dropdown.querySelector('button');
  const menu = dropdown.querySelector('.dropdown-menu');
  const rect = button.getBoundingClientRect();
  menu.style.top = rect.bottom + 'px';
  menu.style.left = rect.left + 'px';
  dropdown.classList.add('open');
  button.setAttribute('aria-expanded', 'true');
}

function closeAll() {
  for (const d of dropdowns) {
    d.classList.remove('open');
    d.querySelector('button').setAttribute('aria-expanded', 'false');
  }
}

for (const dropdown of dropdowns) {
  const button = dropdown.querySelector('button');

  button.addEventListener('click', function (e) {
    e.stopPropagation();
    if (dropdown.classList.contains('open')) {
      closeAll();
    } else {
      openDropdown(dropdown);
    }
  });

  // Mark the dropdown that contains the current page so the button
  // highlights, and scroll it into view on narrow screens.
  if (dropdown.querySelector('[aria-current="page"]')) {
    dropdown.classList.add('has-current');
    const left = button.getBoundingClientRect().left - nav.getBoundingClientRect().left + nav.scrollLeft;
    nav.scrollLeft = left - (nav.clientWidth - button.offsetWidth) / 2;
  }
}

// Close any open dropdown when clicking outside it.
document.addEventListener('click', closeAll);

// Close on Escape.
document.addEventListener('keydown', function (e) {
  if (e.key === 'Escape') closeAll();
});

// If the current page is the editor link, scroll it into view instead.
const editorLink = nav.querySelector('.editor-link[aria-current="page"]');
if (editorLink) {
  const left = editorLink.getBoundingClientRect().left - nav.getBoundingClientRect().left + nav.scrollLeft;
  nav.scrollLeft = left - (nav.clientWidth - editorLink.offsetWidth) / 2;
}
