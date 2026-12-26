// Runs the edge between the settings and the preview, which the user drags to resize the
// settings, and the buttons that hide the settings and show them again. The browser
// remembers the width and whether the settings are hidden, for all pages together.
//
// This is a classic script like buttons.js, so the settings have their width before the
// first paint. The style in page.html limits the width to what the window has room for. On
// a phone, the settings are below the preview, and the style ignores all of this.
{
  const storageKey = 'hexgrid-sidebar';
  const minWidth = 300;
  const maxWidth = 640;
  // If the user drags the edge so far that the settings would be narrower than this, the
  // page hides them.
  const hideWidth = 180;
  const keyStep = 20;

  const root = document.documentElement;
  const settings = document.querySelector('aside');
  const edge = document.getElementById('sidebarEdge');
  const hideButton = document.getElementById('hideSidebarButton');
  const showButton = document.getElementById('showSidebarButton');
  // width is null if the user has not chosen one. The style then has the usual width.
  let width = null;
  let hidden = false;

  try {
    const saved = JSON.parse(localStorage.getItem(storageKey));
    if (Number.isFinite(saved?.width)) width = saved.width;
    hidden = saved?.hidden === true;
  } catch (error) {
    // The page works without storage.
  }

  function apply() {
    if (width === null) root.style.removeProperty('--sidebar-width');
    else root.style.setProperty('--sidebar-width', `${width}px`);
    root.toggleAttribute('data-sidebar-hidden', hidden);
    if (!hidden) edge.setAttribute('aria-valuenow', Math.round(settings.offsetWidth));
  }

  function save() {
    try {
      localStorage.setItem(storageKey, JSON.stringify({ width, hidden }));
    } catch (error) {
      // The page works without storage.
    }
  }

  function setHidden(next) {
    hidden = next;
    apply();
    save();
  }

  // resize sets the width and returns the one that fits the window.
  function resize(next) {
    width = Math.min(Math.max(next, minWidth), maxWidth);
    apply();
    return settings.offsetWidth;
  }

  hideButton.addEventListener('click', () => {
    setHidden(true);
    showButton.focus({ focusVisible: false });
  });
  showButton.addEventListener('click', () => {
    setHidden(false);
    hideButton.focus({ focusVisible: false });
  });

  // While the user drags, the edge can disappear together with the settings, so the whole
  // page follows the pointer.
  let drag = null;
  edge.addEventListener('pointerdown', event => {
    if (event.button !== 0) return;
    event.preventDefault();
    const box = settings.getBoundingClientRect();
    drag = { id: event.pointerId, left: box.left, offset: event.clientX - box.right, before: width, moved: false };
    root.toggleAttribute('data-sidebar-moving', true);
  });
  root.addEventListener('pointermove', event => {
    if (event.pointerId !== drag?.id) return;
    // An earlier capture would send the double-click to the page instead of the edge.
    if (!drag.moved) root.setPointerCapture(event.pointerId);
    drag.moved = true;
    const next = event.clientX - drag.offset - drag.left;
    hidden = next < hideWidth;
    if (hidden) {
      // The settings have their old width when the user shows them again.
      width = drag.before;
      apply();
    } else {
      resize(next);
    }
  });
  function endDrag(event) {
    if (event.pointerId !== drag?.id) return;
    if (drag.moved) {
      if (!hidden) width = settings.offsetWidth;
      save();
    }
    drag = null;
    root.toggleAttribute('data-sidebar-moving', false);
  }
  root.addEventListener('pointerup', endDrag);
  root.addEventListener('pointercancel', endDrag);

  edge.addEventListener('dblclick', () => {
    width = null;
    apply();
    save();
  });
  edge.addEventListener('keydown', event => {
    const step = { ArrowLeft: -keyStep, ArrowRight: keyStep }[event.key];
    if (step) width = resize(settings.offsetWidth + step);
    else if (event.key === 'Enter') hideButton.click();
    else return;
    save();
    event.preventDefault();
    // The arrow keys also switch between the versions.
    event.stopPropagation();
  });

  edge.setAttribute('aria-valuemin', minWidth);
  edge.setAttribute('aria-valuemax', maxWidth);
  apply();
}
