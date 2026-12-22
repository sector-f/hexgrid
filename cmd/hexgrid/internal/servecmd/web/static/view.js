// createViewControls runs the View section of a settings form, which the
// viewFields template in view.html renders. The generator pages and the editor
// both use it. It returns null if the page has no View section, because the
// landscape generator offers only the flat view. Otherwise, it returns an
// object with these methods:
//
//   - value returns the chosen view as the server expects it in the "View"
//     field of a request. For the flat view, it returns only the name.
//   - load shows a view that value returned or that the metadata of an SVG
//     holds. It shows the flat view if the argument is not a view.
//   - sync shows, hides, enables, and disables the inputs that depend on
//     other inputs. The page calls it after each change.
//   - isFlat reports whether the flat view is chosen.
//
// The tilted view and the city view have the same options. Each keeps its own
// values while the user switches between the views.
export function createViewControls() {
  const block = document.getElementById('viewData');
  if (!block) return null;
  // Defaults maps the name of each view to its default options, and Skies
  // lists the background colors.
  const { Defaults: defaults, Skies: skies } = JSON.parse(block.textContent);
  const colorFields = ['SkyColor', 'HorizonColor', 'SunColor', 'SunsetColor', 'FogColor'];
  const inputs = Object.fromEntries([...document.querySelectorAll('[data-view]')].map(input => [input.dataset.view, input]));
  const remembered = {};
  let shown = 'flat';

  function read() {
    const options = {};
    for (const [name, input] of Object.entries(inputs)) {
      if (input.type === 'checkbox') options[name] = input.checked;
      else if (input.type === 'number') options[name] = Number(input.value);
      else options[name] = input.value;
    }
    return options;
  }

  // hexColor converts any color that the browser knows, such as a color name
  // from the command line, to the form that a color input needs.
  function hexColor(color, fallback) {
    if (!CSS.supports('color', color)) return fallback;
    const context = document.createElement('canvas').getContext('2d');
    context.fillStyle = color;
    return context.fillStyle.startsWith('#') ? context.fillStyle : fallback;
  }

  function showSkyColors() {
    const sky = skies.find(s => s.Name === inputs.Sky.value);
    if (sky) for (const name of colorFields) inputs[name].value = sky[name];
  }

  // show copies options into the inputs. The colors that the options leave
  // empty are the colors of the sky.
  function show(options) {
    for (const [name, input] of Object.entries(inputs)) {
      if (colorFields.includes(name)) continue;
      if (input.type === 'checkbox') input.checked = !!options[name];
      else input.value = options[name];
    }
    showSkyColors();
    for (const name of colorFields) {
      if (options[name]) inputs[name].value = hexColor(options[name], inputs[name].value);
    }
    shown = options.Name;
  }

  function load(view) {
    const name = view && Object.hasOwn(defaults, view.Name) ? view.Name : 'flat';
    const options = { ...defaults[name] };
    if (name !== 'flat') {
      for (const [field, value] of Object.entries(options)) {
        if (typeof view[field] === typeof value) options[field] = value === null ? value : view[field];
      }
    }
    show(options);
    sync();
  }

  function value() {
    const options = read();
    if (options.Name === 'flat') return { Name: 'flat' };
    // Without a sky, the fog takes the color of the canvas background.
    if (options.Sky === 'none') for (const name of colorFields) options[name] = '';
    return options;
  }

  function sync() {
    const { Name: name, Sky: sky, Horizon: horizon, ShowSun: sun, Shadows: shadows, Fog: fog } = read();
    document.getElementById('viewOptions').hidden = name === 'flat';
    const noSky = sky === 'none' || horizon === 0;
    const disable = (names, disabled) => { for (const field of names) inputs[field].disabled = disabled; };
    // The canvas background replaces the sky color as the color of the ground
    // only if the canvas has one, so the sky color matters without a horizon.
    disable(['SkyColor'], sky === 'none');
    disable(['HorizonColor', 'ShowSun', 'ShowSkyline', 'ShowStars'], noSky);
    disable(['SunColor', 'SunsetColor', 'SunX', 'SunHeight', 'SunSize'], noSky || !sun);
    disable(['LightHeight'], !shadows);
    disable(['FogColor'], sky === 'none' || fog === 0);
  }

  // These listeners run before the event bubbles to the form, so the form's own
  // listeners read the new values.
  inputs.Name.addEventListener('change', () => {
    const name = inputs.Name.value;
    remembered[shown] = { ...read(), Name: shown };
    show(remembered[name] || defaults[name]);
  });
  inputs.Sky.addEventListener('change', showSkyColors);

  load(null);
  return { value, load, sync, isFlat: () => inputs.Name.value === 'flat' };
}
