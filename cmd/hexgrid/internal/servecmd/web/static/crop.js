// shapes selects the elements that a crop can leave out. Any other element stays.
const shapes = 'path, polygon, polyline, line, circle, ellipse, rect, text';

// largest returns the largest number that pattern finds in text, or 0.
function largest(text, pattern) {
  let result = 0;
  for (const [, number] of text.matchAll(pattern)) result = Math.max(result, Number(number));
  return result;
}

// boundsOf returns the rectangle around a rectangle that matrix transforms.
function boundsOf({ x, y, width, height }, matrix) {
  const corners = [[x, y], [x + width, y], [x, y + height], [x + width, y + height]].map(([x, y]) => new DOMPoint(x, y).matrixTransform(matrix));
  const xs = corners.map(p => p.x);
  const ys = corners.map(p => p.y);
  const left = Math.min(...xs);
  const top = Math.min(...ys);
  return { x: left, y: top, width: Math.max(...xs) - left, height: Math.max(...ys) - top };
}

// createCropper returns a function that makes an SVG of a part of a design. text is the
// SVG of the whole design.
//
// A browser needs much less time to draw such an SVG than to draw the same part of the
// whole one. The crop leaves out the shapes that are not near the part. It also limits
// the glow to the part. A browser would otherwise blur the whole design, and the time
// for that grows with the zoom.
//
// The argument of the function is the part, { x, y, width, height }, as shares of the
// size of the design from 0 to 1. The part can extend past the design.
export function createCropper(text) {
  const svg = document.adoptNode(new DOMParser().parseFromString(text, 'image/svg+xml').documentElement);
  // The metadata is only for opening the file again.
  svg.querySelector('metadata')?.remove();
  const [pageX, pageY, pageWidth, pageHeight] = svg.getAttribute('viewBox').trim().split(/[\s,]+/).map(Number);
  // margin is how far a shape can reach past its bounding box, which does not include
  // its stroke and its glow. A blur ends at 3 standard deviations. The miter of a stroke
  // reaches at most 2 stroke widths from the line.
  const margin = 3 * largest(text, /stdDeviation="([\d.]+)/g) + 2 * Math.max(1, largest(text, /stroke-width[=:]\s*"?([\d.]+)/g));

  // matrixOf returns the matrix from the coordinates of an element to those of the page.
  const matrices = new Map([[svg, new DOMMatrix()]]);
  function matrixOf(element) {
    let matrix = matrices.get(element);
    if (!matrix) {
      const own = element.transform?.baseVal.consolidate()?.matrix;
      matrix = matrixOf(element.parentNode);
      if (own) matrix = matrix.multiply(DOMMatrix.fromMatrix(own));
      matrices.set(element, matrix);
    }
    return matrix;
  }

  // measure returns the bounding box of each shape on the page, or null for a shape that
  // must stay because another element refers to it. An element has a bounding box only
  // while it is in the document. The shadow root keeps the styles and the ids of the
  // page and of the design apart.
  function measure() {
    const host = document.createElement('div');
    host.style.cssText = 'all: initial; position: fixed; width: 0; height: 0; overflow: hidden; visibility: hidden';
    host.attachShadow({ mode: 'open' }).append(svg);
    document.body.append(host);
    try {
      return [...svg.querySelectorAll(shapes)].map(shape => {
        if (shape.closest('defs, mask, clipPath')) return null;
        const box = shape.getBBox();
        const matrix = matrixOf(shape);
        return matrix.isIdentity ? box : boundsOf(box, matrix);
      });
    } finally {
      svg.remove();
      host.remove();
    }
  }
  const boxes = measure();

  // The areas of the filters are in the coordinates of the elements that use them.
  const filters = [...svg.querySelectorAll('filter[filterUnits="userSpaceOnUse"]')].map(filter => ({
    id: filter.id,
    area: Object.fromEntries(['x', 'y', 'width', 'height'].map(name => [name, Number(filter.getAttribute(name))])),
    matrices: [...svg.querySelectorAll(`[filter="url(#${CSS.escape(filter.id)})"]`)].map(user => matrixOf(user).inverse())
  }));

  return part => {
    const view = { x: pageX + part.x * pageWidth, y: pageY + part.y * pageHeight, width: part.width * pageWidth, height: part.height * pageHeight };
    const near = { x: view.x - margin, y: view.y - margin, width: view.width + 2 * margin, height: view.height + 2 * margin };
    const crop = svg.cloneNode(true);
    crop.setAttribute('viewBox', [view.x, view.y, view.width, view.height].join(' '));
    crop.setAttribute('preserveAspectRatio', 'none');
    crop.querySelectorAll(shapes).forEach((shape, i) => {
      const box = boxes[i];
      if (box && (box.x > near.x + near.width || box.y > near.y + near.height || box.x + box.width < near.x || box.y + box.height < near.y)) shape.remove();
    });
    for (const { id, area, matrices } of filters) {
      if (!matrices.length) continue;
      const parts = matrices.map(matrix => boundsOf(near, matrix));
      const left = Math.max(area.x, Math.min(...parts.map(p => p.x)));
      const top = Math.max(area.y, Math.min(...parts.map(p => p.y)));
      const right = Math.min(area.x + area.width, Math.max(...parts.map(p => p.x + p.width)));
      const bottom = Math.min(area.y + area.height, Math.max(...parts.map(p => p.y + p.height)));
      const filter = crop.querySelector(`#${CSS.escape(id)}`);
      for (const [name, value] of Object.entries({ x: left, y: top, width: Math.max(right - left, 0), height: Math.max(bottom - top, 0) })) filter.setAttribute(name, value);
    }
    return crop;
  };
}
