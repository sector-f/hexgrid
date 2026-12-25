import { typesText } from './panel.js';

const maxSteps = 200;

// createHistory runs the undo and redo buttons and their keys. Each step is the
// text of all settings of the page.
//
//   - read returns the settings of the page as text.
//   - write shows the settings of such a text.
//
// The page calls record after each change. Changes with the same source that follow
// each other quickly, such as those of a slider that moves, become one step.
export function createHistory({ read, write }) {
  const undoButton = document.getElementById('undoButton');
  const redoButton = document.getElementById('redoButton');
  let past = [];
  let future = [];
  let present = null;
  let lastSource = null;
  let lastTime = 0;

  function sync() {
    undoButton.disabled = past.length === 0;
    redoButton.disabled = future.length === 0;
  }

  function record(source = null) {
    const next = read();
    if (next === present) return;
    const now = Date.now();
    const continues = source !== null && source === lastSource && now - lastTime < 1200;
    if (present !== null && !continues) past.push(present);
    if (past.length > maxSteps) past.shift();
    present = next;
    future = [];
    lastSource = source;
    lastTime = now;
    sync();
  }

  function step(from, to) {
    // A change that the page has not recorded yet is a step as well.
    record();
    if (!from().length) return;
    to().push(present);
    present = from().pop();
    lastSource = null;
    write(present);
    sync();
  }
  const undo = () => step(() => past, () => future);
  const redo = () => step(() => future, () => past);

  undoButton.addEventListener('click', undo);
  redoButton.addEventListener('click', redo);
  document.addEventListener('keydown', event => {
    if (!(event.ctrlKey || event.metaKey) || event.altKey) return;
    const key = event.key.toLowerCase();
    if (key !== 'z' && key !== 'y') return;
    // A text input has its own undo.
    if (typesText(event.target) && !event.target.matches('select')) return;
    event.preventDefault();
    if (key === 'y' || event.shiftKey) redo();
    else undo();
  });

  return { record, undo };
}
