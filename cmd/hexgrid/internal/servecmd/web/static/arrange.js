// This module moves and copies items of the editor's drawing. An item is a component or
// a trace, and a component takes its label along. A shift is the difference between two
// cells, { q, r }.
//
// A trace runs from cell to cell along the six directions of the grid, so each cell of
// its path must lie in one of these directions from the cell before it.

const same = (a, b) => a.q === b.q && a.r === b.r;
const plus = (cell, shift) => ({ q: cell.q + shift.q, r: cell.r + shift.r });
const cellsOf = trace => [trace.start, ...trace.path];
const endOf = trace => trace.path[trace.path.length - 1];
const componentsAt = (doc, cell) => doc.components.filter(c => same(c, cell));
const labelOf = (doc, c) => doc.labels.find(l => same(l, c) && l.layer === c.layer);

// aligned reports whether a straight line of the grid joins two cells.
function aligned(a, b) {
  const q = b.q - a.q;
  const r = b.r - a.r;
  return q === 0 || r === 0 || q + r === 0;
}

// corners returns the two cells where a trace between two cells can turn, for cells that
// no straight line joins.
function corners(a, b) {
  const q = b.q - a.q;
  const r = b.r - a.r;
  // The shift is the sum of two neighboring directions.
  let first;
  if (q * r > 0) first = { q, r: 0 };
  else if (Math.abs(q) > Math.abs(r)) first = { q: q + r, r: 0 };
  else first = { q: 0, r: q + r };
  return [plus(a, first), { q: b.q - first.q, r: b.r - first.r }];
}

// tidy removes the cells of a path where it does not turn, and the parts where it goes
// back over itself.
function tidy(cells) {
  const result = [];
  for (const cell of cells) {
    result.push(cell);
    for (let n = result.length; n > 1; n = result.length) {
      const [a, b, c] = [result[n - 3], result[n - 2], result[n - 1]];
      if (same(b, c)) result.pop();
      else if (n > 2 && aligned(a, b) && aligned(b, c) && aligned(a, c) && straight(a, b, c)) result.splice(n - 2, 1);
      else break;
    }
  }
  return result;
}

// straight reports whether three cells lie on one line of the grid.
const straight = (a, b, c) => (b.q - a.q) * (c.r - a.r) === (b.r - a.r) * (c.q - a.q);

// reroute returns the cells of a path whose last cell moves to end. It keeps the rest of
// the path and adds a corner if it must. Of the two possible corners, it prefers one that
// lets the path go on in its direction.
function reroute(cells, end) {
  const kept = cells.slice(0, -1);
  const last = kept[kept.length - 1];
  if (aligned(last, end)) return tidy([...kept, end]);
  const paths = corners(last, end).map(corner => tidy([...kept, corner, end]));
  return paths[1].length < paths[0].length ? paths[1] : paths[0];
}

// setTerminal gives a trace the kind of end that its place allows. Only a trace that ends
// at a component can stop at its border, and a closed loop has no pad.
function setTerminal(doc, trace) {
  if (componentsAt(doc, endOf(trace)).length === 0) trace.hideTerminal = same(trace.start, endOf(trace));
}

function setCells(trace, cells) {
  trace.start = cells[0];
  trace.path = cells.slice(1);
}

// clearTargets removes the components, and their labels, whose cell and layer the targets
// take. It leaves the components in keep.
function clearTargets(doc, targets, keep = []) {
  const place = c => `${c.q},${c.r},${c.layer}`;
  const taken = new Set(targets.map(place));
  const gone = new Set(doc.components.filter(c => !keep.includes(c) && taken.has(place(c))));
  const goneFrom = new Set([...gone].map(place));
  const kept = new Set(keep.map(place));
  doc.components = doc.components.filter(c => !gone.has(c));
  doc.labels = doc.labels.filter(l => kept.has(place(l)) || !goneFrom.has(place(l)));
}

// moveItems moves components and traces of doc. The other traces that start or end at a
// moved component follow it. If both ends of a trace follow, moveItems moves the whole
// trace. If only one end follows, moveItems reroutes the trace to the new cell. A moved component replaces the
// component that its layer has on the new cell.
export function moveItems(doc, components, traces, shift) {
  const moved = new Set(components);
  const cells = components.filter(c => componentsAt(doc, c).every(other => moved.has(other))).map(c => ({ q: c.q, r: c.r }));
  const follows = cell => cells.some(other => same(cell, other));
  const labels = components.map(c => labelOf(doc, c)).filter(Boolean);
  const dropped = new Set();
  const changed = [];
  for (const trace of doc.traces) {
    const startFollows = follows(trace.start);
    const endFollows = follows(endOf(trace));
    let path = cellsOf(trace);
    if (traces.includes(trace) || (startFollows && endFollows)) path = path.map(cell => plus(cell, shift));
    else if (endFollows) path = reroute(path, plus(endOf(trace), shift));
    else if (startFollows) path = reroute(path.reverse(), plus(trace.start, shift)).reverse();
    else continue;
    // A trace whose two ends meet has nothing left to connect.
    if (path.length < 2) dropped.add(trace);
    else setCells(trace, path);
    changed.push(trace);
  }
  doc.traces = doc.traces.filter(trace => !dropped.has(trace));
  clearTargets(doc, components.map(c => ({ ...plus(c, shift), layer: c.layer })), components);
  for (const item of [...components, ...labels]) Object.assign(item, plus(item, shift));
  for (const trace of changed) setTerminal(doc, trace);
}

// copyItems returns a copy of components, their labels, and traces.
export function copyItems(doc, components, traces) {
  return structuredClone({ components, traces, labels: components.map(c => labelOf(doc, c)).filter(Boolean) });
}

// cellsOfCopy returns every cell that a copy uses.
export function cellsOfCopy(copy) {
  return [...copy.components, ...copy.traces.flatMap(cellsOf)];
}

// onePerPlace returns a copy without the components, and their labels, that would share a
// cell and a layer with another component of the copy once layerOf has mapped their layers.
// It keeps the component whose layer stays the same, or else the one from the highest layer.
function onePerPlace(copy, layerOf) {
  const stays = c => layerOf(c.layer) === c.layer;
  const kept = new Map();
  for (const c of copy.components) {
    const place = `${c.q},${c.r},${layerOf(c.layer)}`;
    const other = kept.get(place);
    if (!other || stays(c) || (!stays(other) && c.layer > other.layer)) kept.set(place, c);
  }
  const components = [...kept.values()];
  return { components, traces: copy.traces, labels: components.map(c => labelOf(copy, c)).filter(Boolean) };
}

// pasteItems adds a copy to doc. layerOf maps the layer of an item to the layer that gets
// it. A component replaces the one that its layer has on the cell. pasteItems returns the
// new components and traces, and the number of components that onePerPlace left out.
export function pasteItems(doc, copy, shift, layerOf = layer => layer) {
  const { components, traces, labels } = structuredClone(onePerPlace(copy, layerOf));
  for (const item of [...components, ...labels]) Object.assign(item, plus(item, shift));
  for (const trace of traces) setCells(trace, cellsOf(trace).map(cell => plus(cell, shift)));
  for (const item of [...components, ...labels, ...traces]) item.layer = layerOf(item.layer);
  clearTargets(doc, components);
  doc.components.push(...components);
  doc.labels.push(...labels);
  doc.traces.push(...traces);
  for (const trace of traces) setTerminal(doc, trace);
  return { components, traces, leftOut: copy.components.length - components.length };
}
