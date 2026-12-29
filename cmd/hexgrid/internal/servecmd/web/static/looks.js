import { fillInput, readInput } from './inputs.js';

// createLooks runs the buttons of the looks, which set the inputs of the screen view.
// The server sends the looks in the screenLooks block of the page, from looks.go. inputs
// lists the inputs of the screen view, and chosen is called after the user chooses a
// look.
//
// sync marks the look that the inputs have, if there is one.
export function createLooks({ inputs, chosen }) {
  const box = document.getElementById('screenLooks');
  if (!box) return { sync() {} };
  const looks = JSON.parse(document.getElementById('screenLookData').textContent);
  // The pattern number, the light of the background, and the areas of the effect belong to the
  // picture instead of the look.
  const own = inputs.filter(input => !['Screen.Seed', 'Screen.Background', 'Screen.TubeArea', 'Screen.GlassArea'].includes(input.name));
  const buttons = [...box.querySelectorAll('button')];

  buttons.forEach((button, i) => button.addEventListener('click', () => {
    for (const input of own) fillInput(input, { Screen: looks[i].screen });
    chosen();
  }));

  return {
    sync() {
      const current = {};
      for (const input of own) readInput(input, current);
      buttons.forEach((button, i) => {
        const same = Object.entries(current.Screen).every(([name, value]) => looks[i].screen[name] === value);
        button.setAttribute('aria-pressed', String(same));
      });
    }
  };
}
