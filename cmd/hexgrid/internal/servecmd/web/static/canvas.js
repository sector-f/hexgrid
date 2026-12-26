// groups lists the canvas sizes that the menus offer: the name, the width and the height in
// inches, and the size that the export menu then selects. A canvas for a screen is 7.2
// inches high at 1080 pixels, so the lines of a design have a similar width on each screen.
const groups = [
  ['Monitor', [
    ['Full HD, 1920 × 1080', 12.8, 7.2, 1920],
    ['WQHD, 2560 × 1440', 12.8, 7.2, 2560],
    ['4K, 3840 × 2160', 12.8, 7.2, 3840],
    ['16:10, 1920 × 1200', 12.8, 8, 1920],
    ['16:10, 2560 × 1600', 12.8, 8, 2560],
    ['Ultrawide, 2560 × 1080', 16, 6.75, 2560],
    ['Ultrawide, 3440 × 1440', 17.2, 7.2, 3440],
    ['Two monitors, 3840 × 1080', 25.6, 7.2, 3840],
    ['Vertical, 1080 × 1920', 7.2, 12.8, 1080]
  ]],
  ['Phone', [
    ['Phone, 1080 × 2400', 5.4, 12, 1080]
  ]],
  ['Poster', [
    ['11 × 17 in', 11, 17],
    ['12 × 18 in', 12, 18],
    ['18 × 24 in', 18, 24],
    ['24 × 36 in', 24, 36],
    ['A4', 8.27, 11.69],
    ['A3', 11.69, 16.54],
    ['A2', 16.54, 23.39]
  ]]
];
const sizes = groups.flatMap(([, entries]) => entries);
const posterExport = '300 DPI';

const same = (a, b) => Math.abs(a - b) < 0.001;

// createCanvasSizes runs the menus with canvas sizes and the button that turns the canvas.
// width and height are the inputs with the size of the canvas.
//
//   - exportSize returns the size that the export menu selects.
//   - chosen is called with a menu or the button after it changes the inputs. Its second
//     argument is the size that the export menu should select, or undefined if that stays.
//
// sync selects the size of the inputs in the menus.
export function createCanvasSizes({ width, height, exportSize, chosen }) {
  const menus = [...document.querySelectorAll('select.canvas-size')];

  for (const menu of menus) {
    const other = new Option('Other size', '');
    // Nobody can choose the option, because the inputs set another size.
    other.hidden = true;
    menu.replaceChildren(other, ...groups.map(([label, entries]) => {
      const group = Object.assign(document.createElement('optgroup'), { label });
      group.append(...entries.map(size => new Option(size[0], sizes.indexOf(size))));
      return group;
    }));
    menu.addEventListener('input', event => event.stopPropagation());
    menu.addEventListener('change', event => {
      event.stopPropagation();
      const size = sizes[menu.value];
      if (!size) return;
      [, width.value, height.value] = size;
      chosen(menu, size[3] ?? posterExport);
      sync();
    });
  }

  const turn = document.getElementById('turnCanvas');
  turn.addEventListener('click', () => {
    [width.value, height.value] = [height.value, width.value];
    chosen(turn);
    sync();
  });

  document.getElementById('exportSize').addEventListener('change', sync);

  function sync() {
    const [w, h] = [Number(width.value), Number(height.value)];
    const fits = sizes.filter(size => same(size[1], w) && same(size[2], h));
    const size = fits.find(size => String(size[3]) === exportSize()) ?? fits[0]
      // The menu has only the upright posters.
      ?? sizes.find(size => !size[3] && same(size[2], w) && same(size[1], h));
    for (const menu of menus) menu.value = size ? sizes.indexOf(size) : '';
  }

  return { sync };
}
