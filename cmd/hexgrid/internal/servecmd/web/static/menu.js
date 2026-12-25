// createMenu runs a button that opens and closes a menu. A click outside of the
// menu and the Escape key close it. opened is called each time that it opens.
export function createMenu(button, menu, opened = () => {}) {
  function set(open) {
    menu.hidden = !open;
    button.setAttribute('aria-expanded', String(open));
    if (open) opened();
  }
  button.addEventListener('click', () => set(menu.hidden));
  document.addEventListener('pointerdown', event => {
    if (!menu.hidden && !menu.contains(event.target) && !button.contains(event.target)) set(false);
  });
  document.addEventListener('keydown', event => {
    if (event.key !== 'Escape' || menu.hidden) return;
    set(false);
    button.focus();
  });
  return { close: () => set(false) };
}
