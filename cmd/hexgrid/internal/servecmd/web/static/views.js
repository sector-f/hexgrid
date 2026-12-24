// createViews runs the switch between the views of a design: the design itself,
// its light, and a lit screen. It shows each element with a data-views attribute
// only in the views that the attribute lists. After the user chooses a view, it
// calls changed.
//
// The current function that it returns gives the name of the view, or null if the
// page has no switch.
export function createViews({ changed }) {
  const inputs = [...document.querySelectorAll('input[name="view"]')];
  const current = () => inputs.length ? inputs.find(input => input.checked).value : null;

  function sync() {
    if (!inputs.length) return;
    for (const element of document.querySelectorAll('[data-views]')) {
      element.hidden = !element.dataset.views.split(' ').includes(current());
    }
  }

  for (const input of inputs) {
    input.addEventListener('change', () => {
      sync();
      changed();
    });
  }
  sync();
  return { current };
}
