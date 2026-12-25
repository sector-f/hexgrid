import { createOpenButton } from './open.js';

const status = document.getElementById('status');

// The landing page cannot show a design itself, so each SVG goes to the page of the
// generator that made it.
createOpenButton({
  canOpen: () => false,
  setStatus: message => { status.textContent = message; }
});
