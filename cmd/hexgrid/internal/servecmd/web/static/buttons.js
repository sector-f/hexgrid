// Draws the cut-corner shape of the buttons. Each button gets an SVG polygon
// that fills the button and draws its 1px outline, and the polygon is redrawn
// whenever the button changes size. The fill and the outline belong to one
// shape that the browser draws in one pass, so the outline stays continuous
// at every zoom level and position. CSS hides the polygon on the buttons that
// have no cut corner.
//
// This is a classic script rather than a module. The pages load it at the end
// of the body, so it runs before the first paint and the buttons never appear
// without their shape. It shapes only the buttons in the page's markup, not
// buttons that other scripts create later.
{
  const SVG_NS = 'http://www.w3.org/2000/svg';

  // The cut removes a right triangle with 9px legs from the bottom-right
  // corner of the button.
  const CUT = 9;

  // The outline is a 1px stroke centered on the polygon, so the polygon runs
  // 0.5px inside the edges of the button. Along the cut, the stroke's center
  // line lies 0.5px inside the cut, which is 0.5 * sqrt(2) px from the cut
  // measured along the right or bottom edge. Each leg of the polygon's cut is
  // therefore 1px shorter than CUT, and 0.5 * sqrt(2) px longer.
  const INSET = 0.5;
  const POLYGON_CUT = CUT - 2 * INSET + Math.SQRT1_2;

  function drawShape(button, width, height) {
    // A button in a closed menu has no size yet.
    if (width === 0) return;
    const right = width - INSET;
    const bottom = height - INSET;
    const points = [
      [INSET, INSET],
      [right, INSET],
      [right, bottom - POLYGON_CUT],
      [right - POLYGON_CUT, bottom],
      [INSET, bottom],
    ];
    const polygon = button.querySelector(':scope > .button-shape polygon');
    // A script that replaces the text of a button also removes the shape. Only buttons
    // without a cut corner get a new text that way.
    if (!polygon) return;
    polygon.setAttribute('points', points.map(point => point.join(',')).join(' '));
  }

  const observer = new ResizeObserver(entries => {
    for (const entry of entries) {
      const size = entry.borderBoxSize[0];
      drawShape(entry.target, size.inlineSize, size.blockSize);
    }
  });

  for (const button of document.querySelectorAll('button')) {
    const svg = document.createElementNS(SVG_NS, 'svg');
    svg.classList.add('button-shape');
    svg.setAttribute('aria-hidden', 'true');
    svg.append(document.createElementNS(SVG_NS, 'polygon'));
    button.prepend(svg);

    // The observer reports each button's size before the next paint, but
    // drawing the shape now also covers renderers that capture the page
    // before the observer's first report.
    const box = button.getBoundingClientRect();
    drawShape(button, box.width, box.height);
    observer.observe(button);
  }
}
