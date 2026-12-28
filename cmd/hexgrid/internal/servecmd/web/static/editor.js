import { cellsOfCopy, copyItems, moveItems, pasteItems } from './arrange.js';
import { createCanvasSizes } from './canvas.js';
import { fetchFile } from './download.js';
import { editorImportKey } from './editorlink.js';
import { createFrameSettings } from './frame.js';
import { fillInput, readInput } from './inputs.js';
import { createLooks } from './looks.js';
import { fetchFromServer, serverError } from './messages.js';
import { createOpenButton } from './open.js';
import { createPanel, typesText } from './panel.js';
import { createPicture } from './picture.js';
import { applyColorPreset, colorPresets, showBackground } from './presets.js';
import { syncTileInputs } from './tiles.js';
import { createResponses } from './responses.js';
import { createVersions } from './versions.js';
import { createViews } from './views.js';
import { createZoom } from './zoom.js';

// defaultLayout is the layout that the page starts with if the browser
// has no saved layout. The server sends it in the editorDefaults block of
// the page, from defaultEditorRequest in editor.go.
const defaultLayout = JSON.parse(document.getElementById('editorDefaults').textContent);
const storageKey = 'hexgrid-editor-layout';
const maxLayers = 32;
const maxUndo = 200;
const SQRT3 = Math.sqrt(3);
// These are the six axial directions to the neighbors of a cell.
const directions = [[1, 0], [0, 1], [-1, 1], [-1, 0], [0, -1], [1, -1]];
// These colors are offered, in order, to each new layer.
const newLayerColors = ['#ff3fb4', '#f7e65c', '#76e39a', '#b967ff', '#ff6a3d', '#8fa8ff', '#ffffff', '#2bd9e6'];
// paintPattern matches the colors that the server accepts. It is the
// same pattern as paintPattern in serve.go.
const paintPattern = /^(#[0-9a-fA-F]{3}([0-9a-fA-F]{3})?|[A-Za-z]{1,32})$/;

// The settings form holds these inputs. Each input's id is also its
// field name in the request that the server renders.
const numberFields = ['width', 'height', 'pitch', 'hexRadius', 'gridStrokeWidth', 'tileVariation', 'tileScale', 'tileOpacity', 'tileDamage', 'tileSeed', 'tileBrightness', 'componentRadius', 'componentStrokeWidth', 'componentMiddleHexagonScale', 'componentInnerHexagonScale', 'traceStrokeWidth', 'traceSpacing', 'nodeRadius', 'labelFontSize', 'labelGap', 'labelPadding', 'labelObjectGap', 'wear', 'wearSeed'];
// regionTiles lists the background tiles that show the regions of a design.
const regionTiles = ['regions', 'shield', 'holo'];
const checkFields = ['showBackgroundGrid', 'omitPartialHexagons'];
// screenInputs holds the inputs of the screen view. Their ids equal their names.
// The saved SVG does not hold their values.
const screenInputs = [...document.querySelectorAll('#settingsForm [name^="Screen."]')];
// settingInputs lists every input of the settings form. An undo step
// that replaces the settings records the values of these inputs.
const settingInputs = [...screenInputs.map(input => input.id), ...numberFields, ...checkFields, 'orientation', 'terminalStyle', 'backgroundMode', 'backgroundColor', 'gridColor', 'backgroundTiles', 'tileColor', 'labelFontFamily', 'labelColorEnabled', 'labelColor', 'frame', 'frameColor', 'frameAccentColor'];
const frameStyles = ['schematic', 'hud'];
// insideLabelScale is the size of the area at the center of a component
// where a click of the label tool puts the label inside the component, as
// a fraction of the component's radius.
const insideLabelScale = 0.4;

const el = id => document.getElementById(id);
const form = el('settingsForm');
const editor = el('editor');
const marks = el('marks');
const guides = el('guides');
const status = el('status');

const toolHints = {
  select: 'Click an item to select it. Drag a box to select several items. Drag the selection to move it. Ctrl+click an item to add it to the selection or to remove it. Press Ctrl+A to select everything, Ctrl+C to copy, Ctrl+X to cut, Ctrl+V to paste, Ctrl+D to duplicate, or Delete to erase the selection.',
  component: 'Click a cell to place a component on the current layer. Drag across several cells to place a component on each of them. If the current layer already has a component on the cell, the editor replaces it.',
  trace: 'Click a component or an empty cell to start a trace. Click again to add a corner. Click a component to end the trace there. Double-click or press Enter to end it in a terminal pad. Press Backspace to remove the last corner and Escape to cancel.',
  label: 'Click the side of a component where you want the label. Click the center of the component to put the label inside it. Click another side of a labeled component to move its label there. Click a label to edit its text.',
  eraser: 'Click an item to erase it. Drag across several items to erase all of them.',
  fill: 'Click a component or trace to move it to the current layer.',
  pan: 'Drag to move the view. While you use another tool, you can move the view by dragging with the right or middle mouse button. You can also hold Space while you drag.'
};
const toolTitles = { select: 'Selection', component: 'Component', trace: 'Trace', label: 'Label', eraser: 'Eraser', fill: 'Move to layer', pan: 'Pan' };

// doc is the drawing: its layers, components, traces, and labels. Undo and
// redo restore earlier copies of it. The drawing settings are not part of
// it. Each label belongs to the component on its cell and layer, and each
// component has at most one label. A label's side is the index in
// directions of the neighbor that the side faces, so the label stays on
// the same side relative to the grid if the orientation changes. The
// regions come from the generator that made the design, and only the
// background tiles show them. The frameSource also comes from the generator. It
// holds what the frame tells about the design, and it is null for a drawing that
// did not come from a generator.
let doc = { layers: [], components: [], traces: [], labels: [], regions: [], frameSource: null };
// Each entry of the undo and redo stacks is { doc, settings }, where doc
// is a snapshot of the drawing. Most steps change only the drawing, and
// their settings are null. A step that changes the settings too, such as
// Reset, records the settings in the form that settingsSnapshot returns.
let undoStack = [];
let redoStack = [];
// knownSettings holds the settings from before the user's next change of them, and
// lastSettingsEdit is the last change, { input, time }.
let knownSettings = null;
let lastSettingsEdit = null;
// editSnapshot is the copy of doc from before the current drag or field
// edit began. The whole drag or edit becomes one undo step.
let editSnapshot = null;

let tool = 'component';
let currentLayer = 0;
let componentStyle = 'single';
let traceEnd = 'pad';
// draft is the trace that the trace tool is drawing: { start, path }.
let draft = null;
// selection lists the selected components and traces as { kind, item }
// entries, where item is the component or trace object itself. The
// entries keep pointing at the right items when erasing or moving other
// items changes the indexes of the arrays.
let selection = [];
let errorTrace = null;
let errorLabel = null;
// dismissedError is the message that the user dismissed last. The page does not show it
// again until a render succeeds without an error.
let dismissedError = null;
// refusal is the message about the last change that the editor took back, or null if the
// user has changed something since then.
let refusal = null;
// accepted reports whether the renderer accepted the drawing from before the changes that
// it has not seen yet.
let accepted = false;
// rejectedDrag reports whether the renderer rejected the last drawing that a drag showed.
// The page takes nothing back during a drag, because the drag can go on to a place where
// the renderer accepts the drawing. It renders again when the drag ends.
let rejectedDrag = false;
// labelEditing is the label whose text the label tool's text box edits:
// { q, r, layer, side, inside, label }, where label is the existing label
// object, or null for a new label.
let labelEditing = null;
let hoverPoint = null;
let dragging = false;
let lastDragCell = null;
// moving is the drag of the selection: where it started, { point, x, y }, on the canvas
// and on the screen, the drawing from before it, the indexes of the selected items, and
// the shift so far. It is null if the user drags nothing.
let moving = null;
// box is the rectangle that the user draws around items to select: { from, to, kept },
// where kept is the selection that the box adds to. It is null if there is none.
let box = null;
// copied holds the items of the last copy, as copyItems returns them.
let copied = null;
let geometry = null;

let currentSVG = '';
// shownRequest is the JSON of the request that the current image shows.
let shownRequest = '';
// renderedCenterlines holds the centerline of each trace in the last image
// that the server rendered, in inches, and renderedTraces holds the JSON of
// each trace as the page sent it for that image. A trace that shares a
// component side with other traces runs beside its lattice line, so the
// marks follow these centerlines instead of the centers of the cells.
let renderedCenterlines = [];
let renderedTraces = [];
// renderedLabelBounds holds the bounds of each label in the last image, in
// inches, or null for a label that the renderer left out, and
// renderedLabels holds the JSON of each label as the page sent it.
let renderedLabelBounds = [];
let renderedLabels = [];
// view is the part of the canvas that is in view, in inches. The zoom
// sets it.
let view = null;
// placement is where the last image shows the design: the position of its top
// left corner on the page, in inches, and its scale. A frame shrinks the design
// and moves it. The editor keeps the design at its own size and position, and it
// places the image so that the two match.
let placement = { x: 0, y: 0, scale: 1 };
let renderTimer = null;
let rendering = false;
let renderPending = false;
// renderController cancels the running render.
let renderController = null;

function num(id) { return Number(el(id).value); }
function sameCell(a, b) { return a.q === b.q && a.r === b.r; }
function plural(count, word) { return count + ' ' + word + (count === 1 ? '' : 's'); }

function setStatus(message, isError = false) {
  status.textContent = message;
  status.classList.toggle('error', isError);
}

// showDrawingError shows an error in the box over the canvas until the user dismisses it.
// It hides the box if there is no error.
function showDrawingError(message) {
  if (!message) dismissedError = null;
  el('drawingErrorText').textContent = message ?? '';
  el('drawingError').hidden = !message || message === dismissedError;
}

// views runs the switch between the design, its light, and the lit screen. The
// tools work in every view.
const views = createViews({
  changed: () => {
    el('showGuides').disabled = views.current() === 'screen';
    drawGuides();
    scheduleRender();
  },
  cancel: () => {
    clearTimeout(renderTimer);
    renderTimer = null;
    renderPending = false;
    renderController?.abort();
  },
  retry: () => {
    responses.forget(withView(layoutText()));
    scheduleRender();
  },
  exporting: {
    name: () => 'editor',
    svg: () => currentSVG,
    light: signal => requestRender(shownRequestAs('light'), signal),
    screen: (query, signal) => fetchFile('/api/editor/render' + query, shownRequestAs('screen'), 'application/json', signal),
    size: () => {
      const { width, height } = shownRequest ? JSON.parse(shownRequest) : { width: num('width'), height: num('height') };
      return [width, height];
    },
    transparent: () => Boolean(shownRequest) && JSON.parse(shownRequest).background === 'none'
  },
  setStatus
});

// layoutText returns the drawing and its settings as text.
function layoutText() { return JSON.stringify(collectRequest()); }

// withView returns the request for the layout of a text in a view.
function withView(text, view = views.current()) {
  return JSON.stringify({ ...JSON.parse(text), View: view });
}
const shownRequestAs = view => withView(shownRequest, view);
const responses = createResponses(requestRender);

const canvasSizes = createCanvasSizes({
  width: el('width'),
  height: el('height'),
  exportSize: views.exports.chosen,
  chosen: (control, exportSize) => {
    if (exportSize) views.exports.choose(exportSize);
    settingsEdited(control);
  }
});

// frameSettings runs the frame menu and the labels of the frame.
const frameSettings = createFrameSettings({ changed: () => settingsEdited(null) });

const looks = createLooks({
  inputs: screenInputs,
  chosen: () => {
    settingsEdited(null);
    // The flat preview would not show the look.
    if (views.current() === 'design') views.set('screen');
  }
});

const panel = createPanel({
  form: el('panelBody'),
  inputs: settingInputs.map(el),
  otherSettings: [{
    group: 'canvas',
    changed: () => frameSettings.labels().length > 0,
    reset: () => frameSettings.setLabels([])
  }],
  page: 'editor'
});

// ---- Grid geometry ----

// readGeometry reads the settings that the editor needs to map between
// grid positions and inches.
function readGeometry() {
  const g = {
    width: num('width'),
    height: num('height'),
    pitch: num('pitch'),
    orientation: el('orientation').value,
    componentRadius: num('componentRadius'),
    traceStrokeWidth: num('traceStrokeWidth'),
    traceSpacing: num('traceSpacing')
  };
  g.valid = [g.width, g.height, g.pitch, g.componentRadius].every(v => Number.isFinite(v) && v > 0) &&
    g.width <= 100 && g.height <= 100 && Number.isFinite(g.traceSpacing);
  return g;
}

// toPoint returns the center of a cell in inches. It matches
// PositionToPoint in internal/gridgeom: the origin is the center of the
// canvas, and in the pointy orientation, q increases to the east and r
// increases to the southeast.
function toPoint(cell) {
  const { width, height, pitch } = geometry;
  if (geometry.orientation === 'flat') {
    return { x: width / 2 + pitch * cell.q * SQRT3 / 2, y: height / 2 + pitch * (cell.q / 2 + cell.r) };
  }
  return { x: width / 2 + pitch * (cell.q + cell.r / 2), y: height / 2 + pitch * cell.r * SQRT3 / 2 };
}

// cellAt returns the cell whose center is nearest to a point in inches.
// It inverts toPoint and then rounds the fractional position to the
// nearest cell.
function cellAt(point) {
  const { width, height, pitch } = geometry;
  const dx = point.x - width / 2;
  const dy = point.y - height / 2;
  let q, r;
  if (geometry.orientation === 'flat') {
    q = dx / (pitch * SQRT3 / 2);
    r = dy / pitch - q / 2;
  } else {
    r = dy / (pitch * SQRT3 / 2);
    q = dx / pitch - r / 2;
  }
  return roundCell(q, r);
}

// roundCell rounds a fractional axial position to a cell. It rounds the
// three cube coordinates (q, r, and s = -q - r), and then it recomputes
// the coordinate that rounding changed the most, so that q + r + s stays 0.
function roundCell(fq, fr) {
  const fs = -fq - fr;
  let q = Math.round(fq);
  let r = Math.round(fr);
  const s = Math.round(fs);
  const dq = Math.abs(q - fq);
  const dr = Math.abs(r - fr);
  const ds = Math.abs(s - fs);
  if (dq > dr && dq > ds) q = -r - s;
  else if (dr > ds) r = -q - s;
  // Adding 0 turns -0 into 0.
  return { q: q + 0, r: r + 0 };
}

function insideCanvas(cell) {
  const p = toPoint(cell);
  const e = 1e-9;
  return p.x >= -e && p.x <= geometry.width + e && p.y >= -e && p.y <= geometry.height + e;
}

// hexPoints returns the corners of a hexagon in the form of an SVG points
// attribute. Like geometry.HexVertices, it starts at the top corner in
// the pointy orientation and at the right corner in the flat orientation.
function hexPoints(center, radius) {
  const start = geometry.orientation === 'flat' ? 0 : -90;
  const points = [];
  for (let i = 0; i < 6; i++) {
    const a = (start + 60 * i) * Math.PI / 180;
    points.push((center.x + radius * Math.cos(a)).toFixed(4) + ',' + (center.y + radius * Math.sin(a)).toFixed(4));
  }
  return points.join(' ');
}

function eventPoint(event) {
  const matrix = editor.getScreenCTM();
  if (!matrix) return null;
  const p = new DOMPoint(event.clientX, event.clientY).matrixTransform(matrix.inverse());
  return { x: p.x, y: p.y };
}

function distanceToSegment(p, a, b) {
  const dx = b.x - a.x;
  const dy = b.y - a.y;
  const lengthSquared = dx * dx + dy * dy;
  let t = lengthSquared ? ((p.x - a.x) * dx + (p.y - a.y) * dy) / lengthSquared : 0;
  t = Math.max(0, Math.min(1, t));
  return Math.hypot(p.x - (a.x + t * dx), p.y - (a.y + t * dy));
}

// ---- Brightness ----

// The drawing holds how much of its light an item or a layer lacks, and the page
// shows how much it has. An item without a dimming is fully lit, so a drawing from
// before the field existed is too. The rounding removes the error of 1 - 0.85.
const roundLight = value => Math.round(value * 1e4) / 1e4;
function brightnessOf(item) { return roundLight(1 - (item.dimming || 0)); }

// dimmingFields returns the fields of an item with a brightness.
function dimmingFields(brightness) {
  return brightness < 1 ? { dimming: roundLight(1 - brightness) } : {};
}

function setBrightness(item, brightness) {
  delete item.dimming;
  Object.assign(item, dimmingFields(brightness));
}

// readBrightness returns the value of a brightness input, or null if it is not
// valid.
function readBrightness(id) {
  const value = el(id).value === '' ? NaN : num(id);
  return value >= 0 && value <= 1 ? value : null;
}

// ---- The drawing ----

function layerVisible(index) { return doc.layers[index] && !doc.layers[index].hidden; }
function layerColor(index) { return doc.layers[index] ? doc.layers[index].color : '#ffffff'; }
function traceCells(trace) { return [trace.start, ...trace.path]; }

// tracePoints returns the points, in inches, of the path that a trace
// follows in the image: the centerline that the server returned for it in
// the last render. If the trace has changed since that render, or the image
// leaves the trace out, tracePoints returns the path through the centers of
// the trace's cells until the next render arrives.
function tracePoints(trace) {
  const index = doc.traces.indexOf(trace);
  const centerline = renderedCenterlines[index];
  if (centerline && renderedTraces[index] === JSON.stringify(trace)) return centerline;
  return traceCells(trace).map(toPoint);
}
function traceEndCell(trace) { return trace.path[trace.path.length - 1]; }

// Each layer can hold its own component at a cell, so a cell can hold
// several components. A trace attaches to the cell, not to one of them.
function hasComponentAt(cell) {
  return doc.components.some(c => sameCell(c, cell));
}

function layerComponentIndex(cell, layer) {
  return doc.components.findIndex(c => sameCell(c, cell) && c.layer === layer);
}

// componentAtPoint returns the index of the visible component whose
// outline contains the point. If several outlines contain it, it returns
// the component whose center is nearest, and of components on the same
// cell, the one on the highest layer. It returns -1 if there is none.
function componentAtPoint(point) {
  let best = -1;
  let bestDistance = Infinity;
  doc.components.forEach((c, i) => {
    if (!layerVisible(c.layer)) return;
    const center = toPoint(c);
    const distance = Math.hypot(point.x - center.x, point.y - center.y);
    const closer = distance < bestDistance || (distance === bestDistance && c.layer > doc.components[best].layer);
    if (distance <= geometry.componentRadius * c.scale && closer) {
      best = i;
      bestDistance = distance;
    }
  });
  return best;
}

// itemAt returns the visible component, trace, or label under a point,
// or null. A label takes priority over the component that it sits in or
// beside, and a component takes priority over the traces that leave it.
// If withLabels is false, itemAt skips the labels.
function itemAt(point, withLabels = true) {
  const label = withLabels ? labelAtPoint(point) : -1;
  if (label >= 0) return { kind: 'label', index: label };
  const component = componentAtPoint(point);
  if (component >= 0) return { kind: 'component', index: component };

  const tolerance = geometry.pitch * 0.2;
  let best = null;
  let bestDistance = Infinity;
  doc.traces.forEach((trace, i) => {
    if (!layerVisible(trace.layer)) return;
    const points = tracePoints(trace);
    const halfWidth = (trace.lines - 1) * geometry.traceSpacing / 2;
    for (let j = 1; j < points.length; j++) {
      const distance = distanceToSegment(point, points[j - 1], points[j]);
      if (distance <= halfWidth + tolerance && distance < bestDistance) {
        best = { kind: 'trace', index: i };
        bestDistance = distance;
      }
    }
  });
  return best;
}

// labelBounds returns the bounds of a label in the last image, or null if
// the renderer left the label out or the label has changed since then.
function labelBounds(label) {
  const index = doc.labels.indexOf(label);
  const bounds = renderedLabelBounds[index];
  return bounds && renderedLabels[index] === JSON.stringify(label) ? bounds : null;
}

// labelAtPoint returns the index of the visible label whose bounds in the
// last image contain the point, or -1 if there is none.
function labelAtPoint(point) {
  return doc.labels.findIndex(label => {
    const b = layerVisible(label.layer) && labelBounds(label);
    return b && point.x >= b.x && point.x <= b.x + b.width && point.y >= b.y && point.y <= b.y + b.height;
  });
}

// labelTargetAt returns the place where a click of the label tool at a
// point puts a label: { component, side, inside }. The component is the
// visible component under the point, or else the highest visible component
// on the cell under the point, so that the pointer can also rest in the
// gap around a component. The side is the side of the component that
// faces the point. If the point lies in the area at the center of the
// component, the label goes inside it instead, unless the component is
// filled. labelTargetAt returns null if there is no component there.
function labelTargetAt(point) {
  let index = componentAtPoint(point);
  if (index < 0) {
    const cell = cellAt(point);
    doc.components.forEach((c, i) => {
      if (sameCell(c, cell) && layerVisible(c.layer) && (index < 0 || c.layer > doc.components[index].layer)) index = i;
    });
  }
  if (index < 0) return null;
  const component = doc.components[index];
  const center = toPoint(component);
  // The side that faces the point is the side whose outward direction
  // has the largest projection of the point. That projection is also the
  // point's distance from the center in the hexagonal metric of the
  // component, so it tells whether the point lies in the inner hexagon.
  let side = 0;
  let reach = -Infinity;
  for (let i = 0; i < 6; i++) {
    const normal = sideNormal(component, i);
    const projection = (point.x - center.x) * normal.x + (point.y - center.y) * normal.y;
    if (projection > reach) {
      reach = projection;
      side = i;
    }
  }
  const innerApothem = geometry.componentRadius * component.scale * insideLabelScale * SQRT3 / 2;
  const inside = component.style !== 'filled' && reach <= innerApothem;
  return { component, side, inside };
}

// sideNormal returns the outward unit vector of a side of a component.
// Side i faces the neighbor in directions[i].
function sideNormal(component, side) {
  const [dq, dr] = directions[side];
  const center = toPoint(component);
  const neighbor = toPoint({ q: component.q + dq, r: component.r + dr });
  return { x: (neighbor.x - center.x) / geometry.pitch, y: (neighbor.y - center.y) / geometry.pitch };
}

// labelClick handles a click of the label tool. A click on a label edits
// its text. A click on a component that has a label on another side, or
// inside it, moves the label there. Any other click on a component opens
// the text box for the component's label.
function labelClick(point) {
  const hit = labelAtPoint(point);
  if (hit >= 0) {
    const label = doc.labels[hit];
    openLabelEditor({ ...label, label });
    return;
  }
  const target = labelTargetAt(point);
  if (!target) return;
  const { component, side, inside } = target;
  const label = labelOf(component);
  const samePlace = label && label.inside === inside && (inside || label.side === side);
  if (label && !samePlace) {
    commit(() => Object.assign(label, { side, inside }));
    return;
  }
  openLabelEditor({ q: component.q, r: component.r, layer: component.layer, side, inside, label: label || null });
}

// labelAnchor returns the point, in inches, where the text box of a label
// appears: the middle of the label's side, one label distance outside the
// component, or the center of the component for a label inside it.
function labelAnchor(place) {
  const component = doc.components.find(c => belongsTo(place, c));
  const center = toPoint(place);
  if (!component || place.inside) return center;
  const normal = sideNormal(component, place.side);
  const distance = geometry.componentRadius * component.scale * SQRT3 / 2 + Math.max(num('labelGap'), 0);
  return { x: center.x + normal.x * distance, y: center.y + normal.y * distance };
}

function openLabelEditor(place) {
  const input = el('labelEditor');
  labelEditing = place;
  input.value = place.label ? place.label.text : '';
  input.hidden = false;
  positionLabelEditor();
  input.focus();
  input.select();
  drawMarks();
}

// positionLabelEditor moves the text box next to the place of the label
// that it edits. The box sits on the far side of that place from the
// component, so that it does not cover the component.
function positionLabelEditor() {
  if (!labelEditing) return;
  const matrix = editor.getScreenCTM();
  if (!matrix) return;
  const anchor = labelAnchor(labelEditing);
  const screen = new DOMPoint(anchor.x, anchor.y).matrixTransform(matrix);
  let shiftX = -50;
  let shiftY = -50;
  if (!labelEditing.inside) {
    const component = doc.components.find(c => belongsTo(labelEditing, c));
    const normal = component ? sideNormal(component, labelEditing.side) : { x: 0, y: 0 };
    if (normal.x > 0.1) shiftX = 0;
    else if (normal.x < -0.1) shiftX = -100;
    else shiftY = normal.y < 0 ? -100 : 0;
  }
  const input = el('labelEditor');
  input.style.left = screen.x + 'px';
  input.style.top = screen.y + 'px';
  input.style.transform = 'translate(' + shiftX + '%, ' + shiftY + '%)';
}

// closeLabelEditor hides the text box. If save is true, it applies the
// text first as one undo step. Text with only spaces erases the label.
function closeLabelEditor(save) {
  const place = labelEditing;
  if (!place) return;
  labelEditing = null;
  const input = el('labelEditor');
  const text = input.value.trim();
  input.hidden = true;
  if (save) {
    commit(() => {
      if (place.label && !text) doc.labels = doc.labels.filter(l => l !== place.label);
      else if (place.label) place.label.text = text;
      else if (text) doc.labels.push({ q: place.q, r: place.r, layer: place.layer, side: place.side, inside: place.inside, text });
    });
  }
  drawMarks();
}

function itemOf(selected) {
  return listOf(selected.kind)[selected.index];
}

// eraseItem erases one component or trace. If erasing a component
// leaves its cell empty, the traces that start or end at the cell stay in
// the drawing, and they end in terminal pads there.
function eraseItem(item) {
  if (item.kind === 'component') {
    const component = doc.components[item.index];
    doc.components.splice(item.index, 1);
    doc.labels = doc.labels.filter(l => !belongsTo(l, component));
    if (!hasComponentAt(component)) padTracesEndingAt([component]);
  } else {
    listOf(item.kind).splice(item.index, 1);
  }
}

// belongsTo reports whether a label belongs to a component.
function belongsTo(label, component) {
  return sameCell(label, component) && label.layer === component.layer;
}

function labelOf(component) {
  return doc.labels.find(l => belongsTo(l, component));
}

// isClosedLoop reports whether a trace starts and ends at the same empty
// cell. The renderer joins the two ends of such a trace and requires it to
// hide its terminal.
function isClosedLoop(trace) {
  return sameCell(trace.start, traceEndCell(trace)) && !hasComponentAt(trace.start);
}

// padTracesEndingAt makes the traces that end at any of the given cells
// end in terminal pads, unless a trace becomes a closed loop. A trace can
// stop at a component's border only if it ends at a component, so the
// editor calls this function for cells that it has just emptied.
function padTracesEndingAt(cells) {
  for (const trace of doc.traces) {
    if (cells.some(cell => sameCell(traceEndCell(trace), cell))) trace.hideTerminal = isClosedLoop(trace);
  }
}

// placeComponent places a component of the current style, size, and
// layer on a cell. If the current layer already has a component on the
// cell, it gives that component those properties instead. It returns
// true if the drawing changed.
function placeComponent(cell) {
  if (!insideCanvas(cell)) return false;
  let scale = num('componentScale');
  if (!(scale > 0 && scale <= 10)) scale = 1;
  const brightness = readBrightness('componentBrightness') ?? 1;
  const properties = { style: componentStyle, scale, layer: currentLayer };
  const i = layerComponentIndex(cell, currentLayer);
  if (i < 0) {
    doc.components.push({ q: cell.q, r: cell.r, ...properties, ...dimmingFields(brightness) });
    return true;
  }
  const c = doc.components[i];
  if (c.style === properties.style && c.scale === properties.scale && c.layer === properties.layer && brightnessOf(c) === roundLight(brightness)) return false;
  Object.assign(c, properties);
  setBrightness(c, brightness);
  return true;
}

// ---- Undo and redo ----

function snapshot() { return JSON.stringify(doc); }

// settingsSnapshot returns the value of every input of the settings
// form, keyed by the input's id, and the labels of the frame.
function settingsSnapshot() {
  const settings = Object.fromEntries(settingInputs.map(id => [id, el(id).type === 'checkbox' ? el(id).checked : el(id).value]));
  settings.frameLabels = frameSettings.labels();
  return settings;
}

function restoreSettings(settings) {
  for (const id of settingInputs) {
    if (el(id).type === 'checkbox') el(id).checked = settings[id];
    else el(id).value = settings[id];
  }
  frameSettings.setLabels(settings.frameLabels);
  knownSettings = settings;
}

// pushUndo adds an undo step that restores the drawing snapshot state. If
// settings is not null, the step also restores those settings.
function pushUndo(state, settings = null) {
  undoStack.push({ doc: state, settings });
  if (undoStack.length > maxUndo) undoStack.shift();
  redoStack = [];
  refusal = null;
}

// pushEdit adds a finished change of the drawing to the undo stack. The editor takes the
// change back if the renderer rejects it. If the renderer had already rejected the drawing
// before, the change stays, because the user may need several changes to correct it.
function pushEdit(state) {
  pushUndo(state);
  undoStack.at(-1).refusable = accepted;
}

// takeBack undoes the last change if the renderer has not accepted it yet, and reports
// whether it did. The user cannot redo the change. A trace that the user has started to
// draw since then stays, and so does the selection if its items still exist.
function takeBack() {
  if (!undoStack.at(-1)?.refusable) return false;
  const kept = draft;
  const selected = selection.map(entry => ({ kind: entry.kind, index: listOf(entry.kind).indexOf(entry.item) }));
  const count = () => ['component', 'trace', 'label'].map(kind => listOf(kind).length).join();
  const before = count();
  restore(undoStack.pop());
  draft = kept;
  if (count() === before) selection = selected.map(({ kind, index }) => ({ kind, item: listOf(kind)[index] }));
  draftChanged();
  updateSelectionPanel();
  return true;
}

// commit applies a change to the drawing as one undo step. If the change
// leaves the drawing as it was, commit adds no undo step.
function commit(change) {
  const before = snapshot();
  change();
  if (snapshot() !== before) {
    pushEdit(before);
    drawingChanged();
  }
}

// beginEdit and endEdit surround a drag or a field edit, which can
// change the drawing many times. The whole drag or edit becomes one undo
// step.
function beginEdit() { editSnapshot = snapshot(); }
function endEdit() {
  if (editSnapshot !== null && snapshot() !== editSnapshot) pushUndo(editSnapshot);
  editSnapshot = snapshot();
  updateUndoButtons();
}

// restore replaces the drawing with an undo or redo entry. If the entry
// has settings, restore also replaces the settings.
function restore(entry) {
  closeLabelEditor(false);
  doc = JSON.parse(entry.doc);
  draft = null;
  selection = [];
  refusal = null;
  if (entry.settings) {
    restoreSettings(entry.settings);
    settingsChanged();
  }
  drawingChanged();
}

// currentEntry returns an entry that brings back the current state when
// another entry is undone or redone. The current entry records the
// settings only if the other entry replaces them.
function currentEntry(other) {
  return { doc: snapshot(), settings: other.settings ? settingsSnapshot() : null };
}

function undo() {
  if (draft) { cancelDraft(); return; }
  if (!undoStack.length) return;
  const entry = undoStack.pop();
  redoStack.push(currentEntry(entry));
  restore(entry);
}

function redo() {
  if (!redoStack.length) return;
  const entry = redoStack.pop();
  undoStack.push(currentEntry(entry));
  restore(entry);
}

function updateUndoButtons() {
  el('undoButton').disabled = !undoStack.length && !draft;
  el('redoButton').disabled = !redoStack.length;
}

// drawingChanged updates everything that depends on the drawing and
// schedules a new render.
function drawingChanged() {
  syncTiles();
  currentLayer = Math.min(currentLayer, doc.layers.length - 1);
  // Drop the entries whose items an erasure or an undo removed.
  selection = selection.filter(entry => listOf(entry.kind).includes(entry.item));
  errorTrace = null;
  errorLabel = null;
  renderLayers();
  updateSelectionPanel();
  updateCounts();
  updateUndoButtons();
  drawMarks();
  scheduleRender();
}

// ---- Layers ----

function addLayer() {
  if (doc.layers.length >= maxLayers) return;
  commit(() => {
    const used = new Set(doc.layers.map(l => l.color));
    const color = newLayerColors.find(c => !used.has(c)) || newLayerColors[0];
    let number = doc.layers.length + 1;
    while (doc.layers.some(l => l.name === 'Layer ' + number)) number++;
    doc.layers.push({ name: 'Layer ' + number, color, hidden: false, glow: false, glowStyle: 'soft', glowBlurRadius: 0.05, glowOpacity: 0.55 });
    currentLayer = doc.layers.length - 1;
  });
}

// moveLayer swaps the current layer with its neighbor above (offset 1)
// or below (offset -1), and it updates the layer of every component and
// trace on the two layers.
function moveLayer(offset) {
  const from = currentLayer;
  const to = from + offset;
  if (to < 0 || to >= doc.layers.length) return;
  commit(() => {
    [doc.layers[from], doc.layers[to]] = [doc.layers[to], doc.layers[from]];
    for (const item of [...doc.components, ...doc.traces, ...doc.labels]) {
      if (item.layer === from) item.layer = to;
      else if (item.layer === to) item.layer = from;
    }
    currentLayer = to;
  });
}

// deleteLayer deletes the current layer together with its components,
// traces, and labels. The traces of other layers that end at a cell that the
// deletion leaves empty end in terminal pads there.
function deleteLayer() {
  if (doc.layers.length <= 1) return;
  const index = currentLayer;
  commit(() => {
    const removed = doc.components.filter(c => c.layer === index);
    doc.components = doc.components.filter(c => c.layer !== index);
    doc.traces = doc.traces.filter(t => t.layer !== index);
    doc.labels = doc.labels.filter(l => l.layer !== index);
    padTracesEndingAt(removed.filter(c => !hasComponentAt(c)));
    for (const item of [...doc.components, ...doc.traces, ...doc.labels]) {
      if (item.layer > index) item.layer--;
    }
    doc.layers.splice(index, 1);
    currentLayer = Math.max(0, index - 1);
  });
}

function selectLayer(index) {
  currentLayer = index;
  renderLayers();
  drawMarks();
}

const eyeOpen = '<svg viewBox="0 0 24 24"><path d="M2 12s3.6-6.5 10-6.5S22 12 22 12s-3.6 6.5-10 6.5S2 12 2 12z"/><circle cx="12" cy="12" r="3"/></svg>';
const eyeClosed = '<svg viewBox="0 0 24 24"><path d="M2 12s3.6-6.5 10-6.5S22 12 22 12s-3.6 6.5-10 6.5S2 12 2 12z"/><path d="M4 20L20 4"/></svg>';

// renderLayers rebuilds the layer list, the current layer's fields, and
// the layer menu of the selection options. Layer names come from the user, so this function sets
// them with textContent.
function renderLayers() {
  const list = el('layerList');
  const menu = el('selectionLayer');
  list.replaceChildren();
  // The hidden blank option shows a selection whose items are on
  // different layers.
  const blank = document.createElement('option');
  blank.value = '';
  blank.hidden = true;
  menu.replaceChildren(blank);

  for (let i = doc.layers.length - 1; i >= 0; i--) {
    const layer = doc.layers[i];
    const count = [...doc.components, ...doc.traces, ...doc.labels].filter(item => item.layer === i).length;

    const row = document.createElement('li');
    row.className = 'layer-row';
    const eye = document.createElement('button');
    eye.type = 'button';
    eye.className = 'eye';
    eye.innerHTML = layer.hidden ? eyeClosed : eyeOpen;
    eye.setAttribute('aria-pressed', String(!layer.hidden));
    eye.setAttribute('aria-label', 'Show ' + layer.name);
    eye.title = layer.hidden ? 'Show this layer' : 'Hide this layer';
    eye.addEventListener('click', () => commit(() => { layer.hidden = !layer.hidden; }));

    const pick = document.createElement('button');
    pick.type = 'button';
    pick.className = 'layer-select';
    pick.setAttribute('aria-pressed', String(i === currentLayer));
    const chip = document.createElement('span');
    chip.className = 'chip';
    chip.style.background = layer.color;
    const name = document.createElement('span');
    name.className = 'name';
    name.textContent = layer.name || 'Untitled';
    const itemCount = document.createElement('span');
    itemCount.className = 'count';
    itemCount.textContent = count;
    itemCount.title = plural(count, 'item');
    pick.append(chip, name, itemCount);
    pick.addEventListener('click', () => selectLayer(i));
    row.append(eye, pick);
    list.append(row);

    const option = document.createElement('option');
    option.value = String(i);
    option.textContent = layer.name || 'Untitled';
    menu.append(option);
  }

  const layer = doc.layers[currentLayer];
  // Updating a field that has focus would move the caret while the user
  // types in it.
  if (document.activeElement !== el('layerName')) el('layerName').value = layer.name;
  el('layerColor').value = layer.color;
  el('layerGlow').checked = layer.glow;
  el('layerGlowBlurRadius').value = layer.glowBlurRadius;
  el('layerGlowOpacity').value = layer.glowOpacity;
  el('layerGlowStyle').value = layer.glowStyle;
  if (document.activeElement !== el('layerBrightness')) el('layerBrightness').value = brightnessOf(layer);
  el('layerGlowStyle').disabled = !layer.glow;
  // The crisp style has no blur.
  const blurs = layer.glow && layer.glowStyle !== 'crisp';
  el('layerGlowBlurRadius').disabled = !blurs;
  el('layerGlowOpacity').disabled = !blurs;
  el('addLayer').disabled = doc.layers.length >= maxLayers;
  el('raiseLayer').disabled = currentLayer >= doc.layers.length - 1;
  el('lowerLayer').disabled = currentLayer <= 0;
  el('deleteLayer').disabled = doc.layers.length <= 1;
  syncPanel();
}

// ---- Traces ----

function draftEnd() { return draft.path.length ? draft.path[draft.path.length - 1] : draft.start; }

// direction returns the axial unit step from cell a toward cell b, which
// must lie on a grid axis through a.
function direction(a, b) {
  const dq = b.q - a.q;
  const dr = b.r - a.r;
  const steps = Math.max(Math.abs(dq), Math.abs(dr), Math.abs(dq + dr));
  return steps ? { q: dq / steps + 0, r: dr / steps + 0 } : null;
}

function draftDirection() {
  if (!draft.path.length) return null;
  const previous = draft.path.length > 1 ? draft.path[draft.path.length - 2] : draft.start;
  return direction(previous, draftEnd());
}

// snapTarget returns the cell where the next segment of the draft would
// end if the user clicked at a point. A segment must follow one of the
// grid axes, so snapTarget tries each of the six directions from the end
// of the draft and keeps the cell nearest to the point. It skips the
// direction that would double back on the last segment, which the
// hexgrid package rejects.
function snapTarget(point) {
  const from = draftEnd();
  const origin = toPoint(from);
  const previous = draftDirection();
  let best = null;
  let bestDistance = Infinity;
  for (const [dq, dr] of directions) {
    if (previous && dq === -previous.q && dr === -previous.r) continue;
    const step = toPoint({ q: from.q + dq, r: from.r + dr });
    const ux = (step.x - origin.x) / geometry.pitch;
    const uy = (step.y - origin.y) / geometry.pitch;
    let k = Math.round(((point.x - origin.x) * ux + (point.y - origin.y) * uy) / geometry.pitch);
    while (k >= 1 && !insideCanvas({ q: from.q + k * dq, r: from.r + k * dr })) k--;
    if (k < 1) continue;
    const cell = { q: from.q + k * dq, r: from.r + k * dr };
    const center = toPoint(cell);
    const distance = Math.hypot(center.x - point.x, center.y - point.y);
    if (distance < bestDistance) {
      best = cell;
      bestDistance = distance;
    }
  }
  return best;
}

// addWaypoint adds a cell to the draft. If the cell continues the last
// segment in the same direction, it moves the end of that segment instead
// of adding a corner.
function addWaypoint(cell) {
  const next = direction(draftEnd(), cell);
  const previous = draftDirection();
  if (previous && next.q === previous.q && next.r === previous.r) {
    draft.path[draft.path.length - 1] = cell;
  } else {
    draft.path.push(cell);
  }
}

// traceStartCell returns the cell where a trace starts if the user clicks
// at a point: the cell of the component under the point, or else the cell
// under the point. It returns null if that cell lies outside the canvas.
function traceStartCell(point) {
  const component = componentAtPoint(point);
  if (component >= 0) {
    const c = doc.components[component];
    return { q: c.q, r: c.r };
  }
  const cell = cellAt(point);
  return insideCanvas(cell) ? cell : null;
}

function traceClick(point) {
  if (!draft) {
    const start = traceStartCell(point);
    if (!start) return;
    draft = { start, path: [] };
  } else {
    const target = snapTarget(point);
    if (!target) return;
    addWaypoint(target);
    if (hasComponentAt(target)) {
      finishDraft();
      return;
    }
  }
  draftChanged();
}

// finishDraft adds the draft to the drawing. If the trace ends at a
// component, the trace tool's "End at a component" choice decides
// whether the trace ends in a terminal pad or stops at the component's
// border. A trace that ends at an empty cell ends in a pad, unless it
// ends at the empty cell where it starts. That trace is a closed loop, so
// its two ends join without pads.
function finishDraft() {
  if (!draft) return;
  if (draft.path.length) {
    let lines = Math.round(num('traceLines'));
    if (!(lines >= 1 && lines <= 8)) lines = 1;
    const trace = {
      start: draft.start,
      path: draft.path,
      lines,
      hideTerminal: false,
      layer: currentLayer,
      ...dimmingFields(readBrightness('traceBrightness') ?? 1)
    };
    trace.hideTerminal = isClosedLoop(trace) || (hasComponentAt(draftEnd()) && traceEnd === 'border');
    commit(() => doc.traces.push(trace));
  }
  draft = null;
  draftChanged();
}

function cancelDraft() {
  draft = null;
  draftChanged();
}

function draftChanged() {
  el('draftActions').hidden = !draft;
  updateUndoButtons();
  drawMarks();
}

// ---- Selection ----

function listOf(kind) { return { component: doc.components, trace: doc.traces, label: doc.labels }[kind]; }
function entryOf(hit) { return { kind: hit.kind, item: itemOf(hit) }; }
function isSelected(entry) { return selection.some(e => e.item === entry.item); }

// commonValue returns the value that every item gives, or undefined if
// the items give different values.
function commonValue(items, value) {
  const first = value(items[0]);
  return items.every(item => value(item) === first) ? first : undefined;
}

// showValue shows a value in a field, or blanks the field if the value
// is undefined because the selected items differ. A blank select shows
// its hidden blank option.
function showValue(id, value) {
  el(id).value = value === undefined ? '' : String(value);
}

// endingTraces returns the selected traces that end at a component.
// Only those traces can stop at a component's border.
function endingTraces() {
  return selection.filter(e => e.kind === 'trace' && hasComponentAt(traceEndCell(e.item))).map(e => e.item);
}

// updateSelectionPanel shows the options that every selected item has.
// Components and traces have a layer and a brightness. Components also have a style and a
// size, traces also have a number of lines and an end, and labels have a
// text, so those options appear only if every selected item has the same
// kind. A label stays on the layer of its component and is as bright as the
// component, so these two options are missing if the selection holds a label. An option whose value differs
// between the items is blank.
function updateSelectionPanel() {
  el('selectionEmpty').hidden = selection.length > 0;
  el('selectionFields').hidden = selection.length === 0;
  if (!selection.length) {
    el('toolOptionsTitle').textContent = toolTitles[tool];
    return;
  }
  const items = selection.map(e => e.item);
  const kinds = new Set(selection.map(e => e.kind));
  const onlyComponents = kinds.size === 1 && kinds.has('component');
  const onlyTraces = kinds.size === 1 && kinds.has('trace');
  const onlyLabels = kinds.size === 1 && kinds.has('label');
  el('selectionComponent').hidden = !onlyComponents;
  el('selectionTrace').hidden = !onlyTraces;
  el('selectionLabel').hidden = !onlyLabels;
  el('selectionLayerOption').hidden = kinds.has('label');
  el('selectionBrightnessOption').hidden = kinds.has('label');
  el('duplicateSelection').hidden = onlyLabels;
  const kind = kinds.size === 1 ? selection[0].kind : 'item';
  el('toolOptionsTitle').textContent = selection.length === 1 ? kind[0].toUpperCase() + kind.slice(1) : plural(selection.length, kind);
  showValue('selectionLayer', commonValue(items, item => item.layer));
  showValue('selectionBrightness', commonValue(items, brightnessOf));
  if (onlyLabels && document.activeElement !== el('selectionText')) showValue('selectionText', commonValue(items, item => item.text));
  if (onlyComponents) {
    showValue('selectionStyle', commonValue(items, item => item.style));
    showValue('selectionScale', commonValue(items, item => item.scale));
  }
  if (onlyTraces) {
    showValue('selectionLines', commonValue(items, item => item.lines));
    const ending = endingTraces();
    el('selectionEnd').disabled = ending.length === 0;
    showValue('selectionEnd', ending.length ? commonValue(ending, t => t.hideTerminal ? 'border' : 'pad') : 'pad');
  }
}

// moveToLayer moves a component or trace, given as a selection entry,
// to a layer. If the layer already has a component on the same cell,
// the moved component replaces it and that component's label. A moved
// component takes its own label along. A label stays on the layer of its
// component, so moveToLayer leaves a label alone.
function moveToLayer(entry, layer) {
  const target = entry.item;
  if (entry.kind === 'label' || target.layer === layer) return;
  if (entry.kind === 'component') {
    const own = labelOf(target);
    doc.components = doc.components.filter(c => c === target || !(sameCell(c, target) && c.layer === layer));
    doc.labels = doc.labels.filter(l => !(sameCell(l, target) && l.layer === layer));
    if (own) own.layer = layer;
  }
  target.layer = layer;
}

// editSelection applies a change to every selected item as one undo
// step.
function editSelection(change) {
  if (selection.length) commit(() => selection.forEach(entry => change(entry.item)));
}

// eraseSelection erases every selected item as one undo step. Erasing an
// item moves the items after it in its list, so it finds each item's
// index again and skips the items that are already gone.
function eraseSelection() {
  if (!selection.length) return;
  commit(() => {
    for (const entry of selection) {
      const index = listOf(entry.kind).indexOf(entry.item);
      if (index >= 0) eraseItem({ kind: entry.kind, index });
    }
  });
}

// selectAt updates the selection after a click with the selection
// tool. A click selects the item under the pointer alone, or clears
// the selection if no item is there. A click with Ctrl (or Command)
// adds the item to the selection, or removes it if it is already
// selected.
function selectAt(point, toggle) {
  const hit = itemAt(point);
  const entry = hit && entryOf(hit);
  if (!toggle) {
    selection = entry ? [entry] : [];
  } else if (entry) {
    selection = isSelected(entry) ? selection.filter(e => e.item !== entry.item) : [...selection, entry];
  }
  updateSelectionPanel();
  drawMarks();
}

// selectItems selects components and traces and shows them.
function selectItems(components, traces) {
  selection = [...components.map(item => ({ kind: 'component', item })), ...traces.map(item => ({ kind: 'trace', item }))];
  updateSelectionPanel();
  drawMarks();
}

function selectedItems(kind) { return selection.filter(entry => entry.kind === kind).map(entry => entry.item); }

function selectAll() {
  setTool('select');
  selectItems(doc.components.filter(c => layerVisible(c.layer)), doc.traces.filter(t => layerVisible(t.layer)));
}

// ---- Moving, copying, and pasting ----

// dragDistance is how far, in CSS pixels, the pointer must move to start a drag, so that a
// click with an unsteady hand moves nothing.
const dragDistance = 4;

// startSelecting handles a press of the select tool. A press on an item starts to move the
// selection, and a press beside all items starts a box.
function startSelecting(event, point) {
  const toggle = event.ctrlKey || event.metaKey;
  const hit = itemAt(point);
  const wasSelected = hit && isSelected(entryOf(hit));
  // A press on one of several selected items keeps them all, because the user may want to
  // drag them. If the press turns out to be a click, it selects the item alone.
  if (toggle || !wasSelected) selectAt(point, toggle);
  const at = { point, x: event.clientX, y: event.clientY };
  if (!hit) {
    box = { ...at, from: point, to: point, kept: toggle ? selection : [] };
  } else if (!toggle) {
    moving = {
      ...at,
      clicked: wasSelected ? point : null,
      started: false,
      base: snapshot(),
      components: movableComponents().map(item => doc.components.indexOf(item)),
      traces: selectedItems('trace').map(item => doc.traces.indexOf(item)),
      shift: { q: 0, r: 0 }
    };
  }
  if (box || moving) editor.setPointerCapture(event.pointerId);
}

// movableComponents returns the selected components, and the ones whose labels are
// selected, because a label moves only with its component.
function movableComponents() {
  return [...new Set([...selectedItems('component'), ...selectedItems('label').map(label => doc.components.find(c => belongsTo(label, c)))])];
}

const farEnough = (start, event) => Math.hypot(event.clientX - start.x, event.clientY - start.y) >= dragDistance;

// moveTo shows the drawing with the selection moved by a shift. It starts from the drawing
// from before the drag each time, so that an item that the selection passes over comes
// back. It ignores a shift that would move an item off the canvas.
function moveTo(shift) {
  if (shift.q === moving.shift.q && shift.r === moving.shift.r) return;
  const next = JSON.parse(moving.base);
  const components = moving.components.map(i => next.components[i]);
  const traces = moving.traces.map(i => next.traces[i]);
  const cells = () => [...components, ...next.traces.flatMap(traceCells)];
  // Some designs have items outside of the canvas from the start.
  const outside = () => cells().filter(cell => !insideCanvas(cell)).length;
  const before = outside();
  moveItems(next, components, traces, shift);
  if (outside() > before) return;
  moving.shift = shift;
  doc = next;
  selectItems(components, traces.filter(trace => next.traces.includes(trace)));
  drawingChanged();
}

function endMove(cancelled = false) {
  const { base, clicked, started } = moving;
  moving = null;
  if (cancelled) {
    doc = JSON.parse(base);
    selection = [];
    drawingChanged();
  } else if (snapshot() !== base) {
    pushEdit(base);
    updateUndoButtons();
    if (rejectedDrag) scheduleRender();
  } else if (clicked && !started) {
    selectAt(clicked, false);
  }
  drawMarks();
}

// selectBox selects the visible items that lie inside the box, in addition to the ones
// from before the box.
function selectBox() {
  const [left, right] = [box.from.x, box.to.x].sort((a, b) => a - b);
  const [top, bottom] = [box.from.y, box.to.y].sort((a, b) => a - b);
  const inside = p => p.x >= left && p.x <= right && p.y >= top && p.y <= bottom;
  const found = [
    ...doc.components.filter(c => layerVisible(c.layer) && inside(toPoint(c))).map(item => ({ kind: 'component', item })),
    ...doc.traces.filter(t => layerVisible(t.layer) && traceCells(t).map(toPoint).every(inside)).map(item => ({ kind: 'trace', item }))
  ];
  selection = [...box.kept, ...found.filter(entry => !box.kept.some(e => e.item === entry.item))];
  updateSelectionPanel();
}

function copySelection() {
  const components = selectedItems('component');
  const traces = selectedItems('trace');
  if (!components.length && !traces.length) return false;
  copied = copyItems(doc, components, traces);
  setStatus('Copied ' + [components.length && plural(components.length, 'component'), traces.length && plural(traces.length, 'trace')].filter(Boolean).join(' and '));
  return true;
}

const shifted = (cell, shift) => ({ q: cell.q + shift.q, r: cell.r + shift.r });

// freeShift returns the smallest shift that puts a copy beside its original, inside the
// canvas and not on other components. If there is none, it returns the smallest shift that
// stays inside the canvas.
function freeShift(copy) {
  const cells = cellsOfCopy(copy);
  const taken = new Set(doc.components.map(c => [c.q, c.r, c.layer].join()));
  let fits = null;
  for (let distance = 1; distance <= 40; distance++) {
    for (const [q, r] of directions) {
      const shift = { q: q * distance, r: r * distance };
      if (!cells.every(cell => insideCanvas(shifted(cell, shift)))) continue;
      fits ??= shift;
      if (copy.components.every(c => !taken.has([c.q + shift.q, c.r + shift.r, c.layer].join()))) return shift;
    }
  }
  return fits;
}

// paste adds the copy to the drawing as one undo step and selects it. Items from a layer
// that no longer exists, or that is hidden, go to the current layer.
function paste(copy, shift) {
  if (!shift || !cellsOfCopy(copy).every(cell => insideCanvas(shifted(cell, shift)))) {
    setStatus('The copy would extend past the edge of the canvas, so the editor did not paste it.', true);
    return;
  }
  if (!drawingAllowed()) return;
  setTool('select');
  let added;
  commit(() => { added = pasteItems(doc, copy, shift, layer => layerVisible(layer) ? layer : currentLayer); });
  selectItems(added.components, added.traces);
  if (added.leftOut) {
    showNotice(['The editor left ' + plural(added.leftOut, 'component') + ' out of the paste. It pastes the components of hidden and deleted layers into the current layer, which can hold only one component in each cell.']);
  }
}

// pasteCopied pastes the last copy around the pointer, or beside the original if the
// pointer is not on the canvas or has not left the original.
function pasteCopied() {
  if (!copied) return;
  let shift = null;
  if (hoverPoint) {
    const points = cellsOfCopy(copied).map(toPoint);
    const middle = axis => (Math.min(...points.map(p => p[axis])) + Math.max(...points.map(p => p[axis]))) / 2;
    shift = shiftBetween({ x: middle('x'), y: middle('y') }, hoverPoint);
  }
  paste(copied, shift && (shift.q || shift.r) ? shift : freeShift(copied));
}

// shiftBetween returns the shift that is closest to the distance between two points.
function shiftBetween(from, to) {
  const origin = toPoint({ q: 0, r: 0 });
  return cellAt({ x: origin.x + to.x - from.x, y: origin.y + to.y - from.y });
}

function duplicateSelection() {
  const copy = copyItems(doc, selectedItems('component'), selectedItems('trace'));
  if (cellsOfCopy(copy).length) paste(copy, freeShift(copy));
}

// ---- Drawing the editor's marks ----

// cellRadius returns the radius of the background grid's hexagons, or
// the radius of a whole cell if the hexagon radius is not valid.
function cellRadius() {
  const radius = num('hexRadius');
  return radius > 0 ? radius : geometry.pitch / SQRT3;
}

// drawGuides outlines the cells of the canvas that are in view, so that
// the user can see the cells even if the rendered SVG has no background
// grid. It draws all of the cells as one path, and it skips the guides
// if more than 20,000 cells are in view. The screen view has no guides, because
// they would spoil the picture.
function drawGuides() {
  if (!geometry.valid || !el('showGuides').checked || views.current() === 'screen') {
    guides.setAttribute('d', '');
    return;
  }
  const { width, height, pitch } = geometry;
  // The part of the canvas that is in view, in inches.
  const left = Math.max(0, view ? view.x : 0);
  const top = Math.max(0, view ? view.y : 0);
  const right = Math.min(width, view ? view.x + view.width : width);
  const bottom = Math.min(height, view ? view.y + view.height : height);
  if (right <= left || bottom <= top || (right - left) * (bottom - top) / (pitch * pitch * SQRT3 / 2) > 20000) {
    guides.setAttribute('d', '');
    return;
  }
  // Find the range of axial coordinates that covers the four corners.
  const corners = [{ x: left, y: top }, { x: right, y: top }, { x: left, y: bottom }, { x: right, y: bottom }].map(cellAt);
  const qs = corners.map(c => c.q);
  const rs = corners.map(c => c.r);
  const radius = pitch / SQRT3;
  const inView = cell => {
    const p = toPoint(cell);
    return p.x >= left - pitch && p.x <= right + pitch && p.y >= top - pitch && p.y <= bottom + pitch;
  };
  let d = '';
  for (let q = Math.min(...qs) - 1; q <= Math.max(...qs) + 1; q++) {
    for (let r = Math.min(...rs) - 1; r <= Math.max(...rs) + 1; r++) {
      const cell = { q, r };
      if (!insideCanvas(cell) || !inView(cell)) continue;
      d += 'M' + hexPoints(toPoint(cell), radius).replaceAll(' ', 'L') + 'Z';
    }
  }
  guides.setAttribute('d', d);
}

// svgElement creates an SVG element and sets its attributes. The marks
// pass every value through setAttribute, so a value that comes from a
// loaded layout, such as a layer color, cannot add markup to the page.
function svgElement(name, attributes) {
  const element = document.createElementNS('http://www.w3.org/2000/svg', name);
  for (const [attribute, value] of Object.entries(attributes)) element.setAttribute(attribute, value);
  return element;
}

function pointList(points) {
  return points.map(p => p.x.toFixed(4) + ',' + p.y.toFixed(4)).join(' ');
}

function componentMark(c, className) {
  return svgElement('polygon', { class: 'mark ' + className, points: hexPoints(toPoint(c), geometry.componentRadius * c.scale) });
}

// traceMarkMargin is how far, in CSS pixels, a trace's mark reaches past
// each side of the lines that the image draws.
const traceMarkMargin = 3;

// traceMarkWidth returns the stroke width of a trace's mark in inches.
// The mark covers all of the trace's lines and reaches traceMarkMargin
// pixels past them, so it shows how wide the trace is at every zoom. If
// the trace width setting is not a positive number, the mark uses only
// the spacing of the lines and the margin.
function traceMarkWidth(trace) {
  const lineWidth = geometry.traceStrokeWidth > 0 ? geometry.traceStrokeWidth : 0;
  const traceWidth = (trace.lines - 1) * Math.max(geometry.traceSpacing, 0) + lineWidth;
  const pixelsPerInch = view && view.scale > 0 ? view.scale : 96;
  return traceWidth + 2 * traceMarkMargin / pixelsPerInch;
}

// traceMark sets the stroke width through the element's style, because
// the page's .mark rule would override a stroke-width attribute. One CSS
// pixel is one user unit of the SVG, and a user unit is one inch.
function traceMark(trace, className) {
  const mark = svgElement('polyline', { class: 'mark line ' + className, points: pointList(tracePoints(trace)) });
  mark.style.strokeWidth = traceMarkWidth(trace).toFixed(5) + 'px';
  return mark;
}

// wedgeMark marks the place of a label: the sextant of the component
// between its center and the label's side, reaching a little past the
// side, or the area at the center of the component for a label inside it.
// The place names its component by q, r, and layer. If color is given,
// the mark uses it instead of the color of its class. The page's .mark
// rules would override fill and stroke attributes, so wedgeMark sets the
// color through the element's style.
function wedgeMark(place, className, color) {
  const component = doc.components.find(c => belongsTo(place, c));
  if (!component) return null;
  const center = toPoint(component);
  const radius = geometry.componentRadius * component.scale;
  let points;
  if (place.inside) {
    points = hexPoints(center, radius * insideLabelScale);
  } else {
    const normal = sideNormal(component, place.side);
    const angle = Math.atan2(normal.y, normal.x);
    const reach = radius * 1.3;
    const corner = offset => ({ x: center.x + reach * Math.cos(angle + offset), y: center.y + reach * Math.sin(angle + offset) });
    points = pointList([center, corner(-Math.PI / 6), corner(Math.PI / 6)]);
  }
  const mark = svgElement('polygon', { class: 'mark wedge ' + className, points });
  if (color) {
    mark.style.stroke = color;
    mark.style.fill = color;
  }
  return mark;
}

// labelMark outlines a label where the last image draws it, or marks its
// place if the renderer left it out of the image.
function labelMark(label, className) {
  const b = labelBounds(label);
  if (!b) return wedgeMark(label, className);
  return svgElement('rect', { class: 'mark label ' + className, x: b.x.toFixed(4), y: b.y.toFixed(4), width: b.width.toFixed(4), height: b.height.toFixed(4) });
}

function entryMark(entry, className) {
  if (entry.kind === 'label') return labelMark(entry.item, className);
  return entry.kind === 'component' ? componentMark(entry.item, className) : traceMark(entry.item, className);
}

function itemMark(item, className) {
  return entryMark({ kind: item.kind, item: itemOf(item) }, className);
}

// misplacedLabels returns the labels of the visible layers that the
// renderer left out of the last image because they do not fit in their
// places.
function misplacedLabels() {
  return doc.labels.filter((label, i) => layerVisible(label.layer) && renderedLabels[i] === JSON.stringify(label) && !renderedLabelBounds[i]);
}

// drawMarks draws the editor's own marks above the rendered SVG: the
// trace that failed to render, the selection, the item or cell under
// the pointer, and the trace that the user is drawing.
function drawMarks() {
  if (!geometry.valid) {
    marks.replaceChildren();
    return;
  }
  const fragment = new DocumentFragment();
  // DocumentFragment.append would add the text "null" for a missing mark.
  const add = mark => { if (mark) fragment.append(mark); };
  for (const entry of selection) add(entryMark(entry, 'selected'));
  // The marks of the trace and the labels that failed to render come after
  // the selection, so that they stay red if the user selects them.
  if (errorTrace !== null && doc.traces[errorTrace]) add(traceMark(doc.traces[errorTrace], 'danger'));
  if (errorLabel !== null && doc.labels[errorLabel]) add(wedgeMark(doc.labels[errorLabel], 'danger'));
  for (const label of misplacedLabels()) add(wedgeMark(label, 'danger'));

  const color = layerColor(currentLayer);
  if (labelEditing) {
    add(wedgeMark(labelEditing, 'hover', layerColor(labelEditing.layer)));
  } else if (hoverPoint && !draft && tool === 'label') {
    // The mark shows where a click puts the label: on the label under the
    // pointer, which a click edits, or else on the side of the component
    // that faces the pointer.
    const hit = labelAtPoint(hoverPoint);
    const target = hit < 0 && labelTargetAt(hoverPoint);
    if (hit >= 0) {
      add(labelMark(doc.labels[hit], 'hover'));
    } else if (target) {
      const { component, side, inside } = target;
      add(componentMark(component, 'hover'));
      add(wedgeMark({ q: component.q, r: component.r, layer: component.layer, side, inside }, 'hover', layerColor(component.layer)));
    }
  } else if (hoverPoint && !draft && !box && !moving?.started) {
    if (tool === 'component') {
      const cell = cellAt(hoverPoint);
      if (insideCanvas(cell)) {
        // The solid outline marks the cell that a click places the
        // component on. It has the size of the background grid's
        // hexagons, so it lines up with the grid at every pitch. The
        // dashed outline shows the size of the component itself.
        let scale = num('componentScale');
        if (!(scale > 0 && scale <= 10)) scale = 1;
        fragment.append(svgElement('polygon', { class: 'mark cell', points: hexPoints(toPoint(cell), cellRadius()) }));
        fragment.append(svgElement('polygon', { class: 'mark ghost', stroke: color, points: hexPoints(toPoint(cell), geometry.componentRadius * scale) }));
      }
    } else if (tool === 'trace') {
      // The mark shows where a click starts the trace: on the component
      // under the pointer, or else on the empty cell under it.
      const component = componentAtPoint(hoverPoint);
      const cell = cellAt(hoverPoint);
      if (component >= 0) fragment.append(componentMark(doc.components[component], 'hover'));
      else if (insideCanvas(cell)) fragment.append(svgElement('polygon', { class: 'mark cell', points: hexPoints(toPoint(cell), cellRadius()) }));
    } else if (tool !== 'pan') {
      const item = itemAt(hoverPoint, tool !== 'fill');
      if (item) fragment.append(itemMark(item, tool === 'eraser' ? 'danger' : 'hover'));
    }
  }

  if (box) {
    add(svgElement('rect', {
      class: 'mark box',
      x: Math.min(box.from.x, box.to.x), y: Math.min(box.from.y, box.to.y),
      width: Math.abs(box.to.x - box.from.x), height: Math.abs(box.to.y - box.from.y)
    }));
  }

  if (draft) {
    const cells = [draft.start, ...draft.path];
    const points = cells.map(toPoint);
    const target = hoverPoint && snapTarget(hoverPoint);
    if (points.length > 1) fragment.append(svgElement('polyline', { class: 'mark draft', stroke: color, points: pointList(points) }));
    if (target) {
      const end = toPoint(target);
      fragment.append(svgElement('polyline', { class: 'mark draft next', stroke: color, points: pointList([points[points.length - 1], end]) }));
      fragment.append(svgElement('circle', { class: 'mark dot', stroke: color, cx: end.x.toFixed(4), cy: end.y.toFixed(4), r: (geometry.pitch * 0.12).toFixed(4) }));
    }
    const start = toPoint(draft.start);
    fragment.append(svgElement('circle', { class: 'mark dot', stroke: color, fill: color, cx: start.x.toFixed(4), cy: start.y.toFixed(4), r: (geometry.pitch * 0.08).toFixed(4) }));
  }
  marks.replaceChildren(fragment);
}

function updateCounts() {
  el('counts').textContent = plural(doc.components.length, 'component') + ', ' + plural(doc.traces.length, 'trace') + ', ' + plural(doc.labels.length, 'label');
}

// ---- Settings and rendering ----

// syncTiles enables the tile settings that the chosen tiles use. Only a
// drawing with regions can use the tiles that show them.
function syncTiles() {
  for (const option of el('backgroundTiles').options) {
    option.disabled = regionTiles.includes(option.value) && !doc.regions.length;
  }
  syncTileInputs();
}

// settingsEdited runs after the user changes a setting. The change becomes an undo step,
// and changes of one input that follow each other quickly, such as those of a slider that
// moves, become one step.
function settingsEdited(input) {
  const settings = settingsSnapshot();
  if (JSON.stringify(settings) !== JSON.stringify(knownSettings)) {
    const now = Date.now();
    const continues = input && lastSettingsEdit?.input === input && now - lastSettingsEdit.time < 1200;
    if (!continues) pushUndo(snapshot(), knownSettings);
    lastSettingsEdit = { input, time: now };
    knownSettings = settings;
    updateUndoButtons();
  }
  settingsChanged();
}

// syncPanel brings the panel up to date with the settings and with the current layer.
function syncPanel() {
  const same = (a, b) => a.toLowerCase() === b.toLowerCase();
  const background = el('backgroundMode').value === 'custom' ? el('backgroundColor').value : '';
  el('colorPreset').value = colorPresets.find(preset => preset.background === background
    && same(preset.grid, el('gridColor').value) && same(preset.base, doc.layers[0].color)
    && (!doc.layers[1] || same(preset.accent, doc.layers[1].color)))?.name ?? '';
  looks.sync();
  canvasSizes.sync();
  panel.sync(() => {
    syncTiles();
    el('labelColor').disabled = !el('labelColorEnabled').checked;
  });
}

function settingsChanged() {
  el('backgroundColorField').hidden = el('backgroundMode').value !== 'custom';
  syncPanel();
  frameSettings.sync();
  geometry = readGeometry();
  if (geometry.valid) {
    showPage();
  } else {
    drawGuides();
  }
  drawMarks();
  scheduleRender();
}

// pageBounds returns the bounds of the page in the coordinates of the design, whose place
// on the page is { x, y, scale }. Without a frame, they are the bounds of the design.
function pageBounds(width, height, { x, y, scale }) {
  // Subtracting from 0 avoids -0.
  return { x: 0 - x / scale, y: 0 - y / scale, width: width / scale, height: height / scale };
}

// showPage fits the outline of the page and the zoom to the page.
function showPage() {
  const page = pageBounds(geometry.width, geometry.height, placement);
  for (const [name, value] of Object.entries(page)) el('pageOutline').setAttribute(name, value);
  // setContent draws the guides.
  zoom.setContent(page.width, page.height, page.x, page.y);
}

function collectRequest() {
  const request = {};
  for (const id of numberFields) request[id] = num(id);
  for (const id of checkFields) request[id] = el(id).checked;
  request.orientation = el('orientation').value;
  request.terminalStyle = el('terminalStyle').value;
  request.gridColor = el('gridColor').value;
  request.backgroundTiles = el('backgroundTiles').value;
  request.tileColor = el('tileColor').value;
  request.background = el('backgroundMode').value === 'custom' ? el('backgroundColor').value : 'none';
  request.labelFontFamily = el('labelFontFamily').value;
  request.labelColor = el('labelColorEnabled').checked ? el('labelColor').value : '';
  request.layers = doc.layers;
  request.components = doc.components;
  request.traces = doc.traces;
  request.labels = doc.labels;
  request.regions = doc.regions;
  request.frame = el('frame').value;
  request.frameColor = el('frameColor').value;
  request.frameAccentColor = el('frameAccentColor').value;
  request.frameLabels = frameSettings.labels();
  request.frameSource = doc.frameSource;
  for (const input of screenInputs) readInput(input, request);
  return request;
}

// loadLayout copies a layout into the drawing and the settings. It copies
// only the fields that the server accepts, so a layout from an older or a
// damaged file cannot add unknown fields to later requests.
function loadLayout(layout) {
  loadDrawing(layout);
  loadSettings(layout);
}

// loadSettings copies the settings of a layout into the settings panel.
// It leaves a setting unchanged if the layout lacks it.
function loadSettings(layout) {
  for (const id of numberFields) if (typeof layout[id] === 'number') el(id).value = layout[id];
  for (const id of checkFields) if (typeof layout[id] === 'boolean') el(id).checked = layout[id];
  if (layout.orientation === 'pointy' || layout.orientation === 'flat') el('orientation').value = layout.orientation;
  // A layout from before the terminal style existed has hollow pads.
  el('terminalStyle').value = ['hollow', 'solid', 'none'].includes(layout.terminalStyle) ? layout.terminalStyle : 'hollow';
  if (typeof layout.background === 'string') showBackground(layout.background);
  // An empty grid color means that the grid uses the color of the first
  // layer. The color input cannot be empty, so it shows that color.
  el('gridColor').value = layout.gridColor || doc.layers[0].color;
  // A layout from before the background tiles existed has none.
  el('backgroundTiles').value = ['mosaic', ...regionTiles].includes(layout.backgroundTiles) ? layout.backgroundTiles : 'none';
  if (typeof layout.tileColor === 'string') el('tileColor').value = layout.tileColor;
  // A layout from before the frame existed has no frame and no wear.
  el('frame').value = frameStyles.includes(layout.frame) ? layout.frame : 'none';
  if (typeof layout.wear !== 'number') el('wear').value = 0;
  // The tiles of a layout from before their brightness existed are fully lit.
  if (typeof layout.tileBrightness !== 'number') el('tileBrightness').value = 1;
  // Not every opened SVG has the settings of the screen view.
  if (layout.Screen) for (const input of screenInputs) fillInput(input, layout);
  if (typeof layout.wearSeed !== 'number') el('wearSeed').value = 0;
  el('frameColor').value = layout.frameColor || doc.layers[0].color;
  el('frameAccentColor').value = layout.frameAccentColor || (doc.layers[1] || doc.layers[0]).color;
  frameSettings.setLabels((Array.isArray(layout.frameLabels) ? layout.frameLabels : []).filter(label => label && label.name)
    .map(label => ({ name: String(label.name), text: String(label.text ?? '') })));
  if (typeof layout.labelFontFamily === 'string') el('labelFontFamily').value = layout.labelFontFamily;
  // An empty label color means that each label uses the color of its
  // layer.
  if (typeof layout.labelColor === 'string') {
    el('labelColorEnabled').checked = paintPattern.test(layout.labelColor);
    el('labelColor').value = el('labelColorEnabled').checked ? layout.labelColor : doc.layers[0].color;
  }
  knownSettings = settingsSnapshot();
}

// frameSourceOf copies what the generator of a design told about it, or returns
// null if the layout has no such data.
function frameSourceOf(source) {
  if (!source || !Array.isArray(source.fields)) return null;
  return {
    fields: source.fields.filter(field => field && field.name).map(field => ({
      role: String(field.role),
      name: String(field.name),
      text: String(field.text ?? ''),
      measure: String(field.measure ?? '')
    })),
    code: String(source.code ?? '0'),
    drawing: String(source.drawing ?? '')
  };
}

// loadDrawing copies the layers, components, traces, and labels of a
// layout into the drawing. It leaves out a label that has no text or no
// component, and every label of a component after the first.
function loadDrawing(layout) {
  const dimming = item => dimmingFields(1 - Math.min(Math.max(Number(item.dimming) || 0, 0), 1));
  const layers = (Array.isArray(layout.layers) ? layout.layers : []).slice(0, maxLayers).map(l => ({
    name: String(l.name ?? ''),
    color: typeof l.color === 'string' && paintPattern.test(l.color) ? l.color : '#ffffff',
    hidden: !!l.hidden,
    glow: !!l.glow,
    // A layer from before the glow style existed has a soft glow.
    glowStyle: ['soft', 'laser', 'crisp'].includes(l.glowStyle) ? l.glowStyle : 'soft',
    glowBlurRadius: Number(l.glowBlurRadius ?? 0.05),
    glowOpacity: Number(l.glowOpacity ?? 0.55),
    ...dimming(l)
  }));
  if (!layers.length) layers.push({ name: 'Base', color: '#ffffff', hidden: false, glow: false, glowStyle: 'soft', glowBlurRadius: 0.05, glowOpacity: 0.55 });
  const layerIndex = value => Math.min(Math.max(Math.trunc(Number(value)) || 0, 0), layers.length - 1);
  const position = p => ({ q: Math.trunc(Number(p && p.q)) || 0, r: Math.trunc(Number(p && p.r)) || 0 });
  doc = {
    layers,
    components: (Array.isArray(layout.components) ? layout.components : []).map(c => ({
      ...position(c),
      style: ['single', 'double', 'triple', 'filled'].includes(c.style) ? c.style : 'single',
      scale: Number(c.scale) || 1,
      layer: layerIndex(c.layer),
      ...dimming(c)
    })),
    traces: (Array.isArray(layout.traces) ? layout.traces : []).filter(t => Array.isArray(t.path) && t.path.length).map(t => ({
      start: position(t.start),
      path: t.path.map(position),
      lines: Math.trunc(Number(t.lines)) || 1,
      hideTerminal: !!t.hideTerminal,
      layer: layerIndex(t.layer),
      ...dimming(t)
    })),
    labels: [],
    regions: (Array.isArray(layout.regions) ? layout.regions : []).filter(region => region && paintPattern.test(region.color)).map(region => ({
      color: region.color,
      runs: (Array.isArray(region.runs) ? region.runs : []).filter(run => Array.isArray(run) && run.length === 4).map(run => run.map(Number)),
      ...dimming(region)
    })),
    frameSource: frameSourceOf(layout.frameSource)
  };
  for (const l of Array.isArray(layout.labels) ? layout.labels : []) {
    const label = {
      ...position(l),
      layer: layerIndex(l.layer),
      side: Math.min(Math.max(Math.trunc(Number(l.side)) || 0, 0), 5),
      inside: !!l.inside,
      text: String(l.text ?? '')
    };
    const owned = doc.components.some(c => belongsTo(label, c));
    if (label.text.trim() && owned && !doc.labels.some(other => belongsTo(other, label))) doc.labels.push(label);
  }
  currentLayer = Math.min(currentLayer, layers.length - 1);
  draft = null;
  selection = [];
}

// scheduleRender asks the server to render the drawing soon. It cancels a
// render that is running, because that render shows an outdated drawing, and a
// render of the screen view can take seconds.
function scheduleRender() {
  renderPending = true;
  views.start();
  renderController?.abort();
  if (!rendering && !renderTimer) renderTimer = setTimeout(render, 60);
}

// requestRender posts the JSON of a request and returns the response.
async function requestRender(body, signal) {
  const response = await fetchFromServer('/api/editor/render', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body,
    signal
  });
  const result = await response.json();
  if (!response.ok) throw Object.assign(new Error(serverError(result, 'The server could not render the drawing.')), { trace: result.trace, label: result.label, rejected: response.status < 500 });
  if (typeof result.svg !== 'string') throw new Error('The server did not return SVG text.');
  return result;
}

async function render() {
  renderTimer = null;
  if (!renderPending) return;
  renderPending = false;
  rendering = true;
  renderController = new AbortController();
  // A newer render or the Cancel button aborts the signal. The page then ignores the
  // result.
  const { signal } = renderController;
  const request = collectRequest();
  // request.traces is the drawing's own array, which can change while the
  // request runs, so record the traces as they are sent.
  const sentTraces = request.traces.map(trace => JSON.stringify(trace));
  const sentLabels = request.labels.map(label => JSON.stringify(label));
  const requestJSON = JSON.stringify(request);
  versions.sync();
  try {
    localStorage.setItem(storageKey, requestJSON);
  } catch (error) {
    // The browser may block storage. The page still works without it.
  }
  setStatus('Rendering…');
  try {
    const body = await responses.get(withView(requestJSON), signal);
    if (signal.aborted) return;
    views.answered();
    // The next render does not wait until this image is sharp.
    const aborted = new Promise(resolve => signal.addEventListener('abort', resolve));
    await Promise.race([showImage(views.image(body), views.sharpener(body), request.width, request.height, body.design), aborted]);
    if (signal.aborted) return;
    currentSVG = body.svg;
    shownRequest = requestJSON;
    views.finish();
    renderedCenterlines = Array.isArray(body.centerlines) ? body.centerlines : [];
    renderedTraces = sentTraces;
    renderedLabelBounds = Array.isArray(body.labels) ? body.labels : [];
    renderedLabels = sentLabels;
    // A change of a setting can correct the drawing too.
    errorTrace = null;
    errorLabel = null;
    drawMarks();
    versions.shown(requestJSON);
    frameSettings.showFields(body.frame);
    accepted = true;
    rejectedDrag = false;
    for (const entry of undoStack) entry.refusable = false;
    const misplaced = misplacedLabels();
    let problem = null;
    if (misplaced.length === 1) {
      const label = misplaced[0];
      problem = 'The label "' + label.text + '" does not fit ' + (label.inside ? 'inside its component' : 'on that side of its component') + ', so the renderer leaves it out of the image.';
    } else if (misplaced.length > 1) {
      problem = misplaced.length + ' labels do not fit where you placed them, so the renderer leaves them out of the image.';
    }
    showDrawingError(refusal ?? problem);
    setStatus(views.taskMessage() ?? ['Up to date', ...(body.notices || [])].join('. '));
  } catch (error) {
    if (!signal.aborted) {
      views.answered(error.unreachable);
      const message = error.message || 'Rendering failed.';
      if (!error.rejected) {
        setStatus(message, true);
      } else if (!dragging && !moving && takeBack()) {
        // The page takes back one change after the other until the renderer accepts the
        // drawing. The number of the trace means nothing to the user.
        dismissedError = null;
        refusal = 'The editor did not make your last change, because the renderer cannot draw the result. ' + message.replace(/^(Trace|Label) \d+/, (_, kind) => 'A ' + kind.toLowerCase());
        showDrawingError(refusal);
      } else {
        errorTrace = typeof error.trace === 'number' ? error.trace : null;
        errorLabel = typeof error.label === 'number' ? error.label : null;
        drawMarks();
        setStatus('The image does not show your last changes', true);
        rejectedDrag = dragging || Boolean(moving);
        if (!rejectedDrag) {
          accepted = false;
          showDrawingError(message.replace(/^(Trace|Label) \d+/, (_, kind) => 'The red ' + kind.toLowerCase()));
        }
      }
    }
  } finally {
    rendering = false;
    if (renderPending && !renderTimer) renderTimer = setTimeout(render, 60);
  }
}

// showImage shows an image file. sharpen gets sharper parts of it, as createPicture
// describes. design is where the image shows the design.
function showImage(file, sharpen, width, height, design) {
  return picture.show(file, () => {
    const moved = JSON.stringify(design) !== JSON.stringify(placement);
    placement = design;
    if (moved && geometry.valid) showPage();
    return pageBounds(width, height, placement);
  }, sharpen);
}

// showNotice lists messages above the canvas until the user dismisses
// them. Some messages come from the server, so it sets them with
// textContent.
function showNotice(messages) {
  const list = el('noticeList');
  list.replaceChildren(...messages.map(message => {
    const item = document.createElement('li');
    item.textContent = message;
    return item;
  }));
  el('notice').hidden = messages.length === 0;
}

// showOpenStatus shows a message about a design that the user opens. An error also goes
// into the notice, because the next render of the open drawing replaces the status.
function showOpenStatus(message, isError) {
  setStatus(message, isError);
  if (isError) showNotice([message]);
}

// importLayout asks the server to regenerate the drawing of an SVG that
// a generator made, from the SVG's metadata, and to convert it into a
// layout. It returns the layout and the server's warnings about ways in
// which the layout can differ from the SVG.
//
// metadata is the parsed metadata, and text is the metadata exactly as the
// SVG holds it. importLayout sends text rather than metadata, because a seed
// is a 64-bit integer, and JSON.parse rounds an integer larger than 2^53 to
// the nearest JavaScript number. A rounded seed would regenerate a different
// drawing.
async function importLayout(metadata, text) {
  return views.run('Importing the ' + metadata.generator + ' drawing…', 'You cancelled the import.', async signal => {
    const response = await fetchFromServer('/api/editor/import', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: text,
      signal
    });
    const body = await response.json();
    if (!response.ok) throw new Error(serverError(body, 'The server could not import the design.'));
    return { layout: body.layout, warnings: body.warnings || [] };
  });
}

// parseMetadata decodes the generation metadata that an SVG holds. It
// returns null if the text is not generation metadata.
function parseMetadata(text) {
  let metadata = null;
  try {
    metadata = JSON.parse(text);
  } catch (error) {
    return null;
  }
  return metadata && typeof metadata.options === 'object' ? metadata : null;
}

// openMetadata replaces the current layout with the layout that
// generation metadata describes. metadata is the parsed metadata, and
// text is the metadata exactly as the SVG holds it. If the editor made the
// SVG, the layout is in the metadata. Otherwise, the server regenerates
// the drawing from the generator name, options, and seed in text. The
// previous drawing and settings go onto the undo stack. If keepPrevious is
// true and the previous drawing was not empty, openMetadata also stages it,
// because the undo stack is lost when the user closes the tab.
async function openMetadata(metadata, text, keepPrevious = false) {
  let layout = metadata.options;
  let warnings = [];
  if (metadata.generator !== 'editor') {
    ({ layout, warnings } = await importLayout(metadata, text));
  }
  // An SVG that records no settings of the screen view leaves them as they are.
  if (metadata.screen) layout = { ...layout, Screen: { ...defaultLayout.Screen, ...metadata.screen } };
  if (keepPrevious && (doc.components.length > 0 || doc.traces.length > 0 || doc.labels.length > 0)) {
    const version = await versions.keep();
    warnings.push('The design replaced the drawing that was open in the editor. ' + (version
      ? 'The editor staged that drawing as version ' + version.number + ', so you can bring it back from the list of versions.'
      : 'Press Undo to bring that drawing and its settings back.'));
  }
  const before = snapshot();
  const settingsBefore = settingsSnapshot();
  loadLayout(layout);
  pushUndo(before, settingsBefore);
  showNotice(warnings);
  settingsChanged();
  drawingChanged();
}

// ---- Tools ----

function setTool(name) {
  if (draft) cancelDraft();
  closeLabelEditor(true);
  tool = name;
  selection = [];
  editor.dataset.tool = name;
  for (const button of document.querySelectorAll('.tool')) button.setAttribute('aria-pressed', String(button.dataset.tool === name));
  for (const options of document.querySelectorAll('[data-options]')) options.hidden = options.dataset.options !== name;
  el('toolOptionsTitle').textContent = toolTitles[name];
  el('toolHint').textContent = toolHints[name];
  updateSelectionPanel();
  drawMarks();
}

function setChoice(attribute, value) {
  for (const button of document.querySelectorAll('[data-' + attribute + ']')) {
    button.setAttribute('aria-pressed', String(button.dataset[attribute] === value));
  }
}

// drawingAllowed reports whether the drawing tools can add to the
// current layer, and it explains why not if the layer is hidden.
function drawingAllowed() {
  if (layerVisible(currentLayer)) return true;
  setStatus('The current layer is hidden. Show it before you draw on it.', true);
  return false;
}

function paintAt(point) {
  const cell = cellAt(point);
  if (lastDragCell && sameCell(cell, lastDragCell)) return;
  lastDragCell = cell;
  if (placeComponent(cell)) drawingChanged();
}

function eraseAt(point) {
  const item = itemAt(point);
  if (!item) return;
  eraseItem(item);
  drawingChanged();
}

editor.addEventListener('pointerdown', event => {
  if (event.button !== 0 || !geometry.valid) return;
  const point = eventPoint(event);
  if (!point) return;
  hoverPoint = point;
  if (tool === 'component' || tool === 'eraser') {
    if (tool === 'component' && !drawingAllowed()) return;
    beginEdit();
    dragging = true;
    lastDragCell = null;
    editor.setPointerCapture(event.pointerId);
    if (tool === 'component') paintAt(point);
    else eraseAt(point);
  } else if (tool === 'label') {
    // A click while the text box is open saves the label that the box
    // edits, and then it acts like any other click.
    closeLabelEditor(true);
    labelClick(point);
  } else if (tool === 'select') {
    startSelecting(event, point);
  } else if (tool === 'fill') {
    const item = itemAt(point, false);
    if (item && drawingAllowed()) commit(() => moveToLayer(entryOf(item), currentLayer));
  }
});

// A press on the canvas would move the focus to the page, which would
// close the text box that a click of the label tool has just opened.
editor.addEventListener('mousedown', event => {
  if (tool === 'label') event.preventDefault();
});

// The trace tool uses mousedown because the detail of a pointerdown event does not count
// the clicks. The second click of a double-click ends the trace without adding a corner.
editor.addEventListener('mousedown', event => {
  if (tool !== 'trace' || event.button !== 0 || !geometry.valid) return;
  const point = eventPoint(event);
  if (!point) return;
  if (event.detail > 1) finishDraft();
  else if (drawingAllowed()) traceClick(point);
});

editor.addEventListener('pointermove', event => {
  if (!geometry.valid) return;
  const point = eventPoint(event);
  if (!point) return;
  hoverPoint = point;
  if (dragging) {
    if (tool === 'component') paintAt(point);
    else if (tool === 'eraser') eraseAt(point);
  } else if (box) {
    box.to = point;
    selectBox();
  } else if (moving && (moving.started || farEnough(moving, event)) && moving.components.length + moving.traces.length > 0) {
    moving.started = true;
    editor.dataset.moving = 'true';
    moveTo(shiftBetween(moving.point, point));
  }
  const cell = cellAt(point);
  el('cursorCell').textContent = insideCanvas(cell) ? 'q ' + cell.q + ', r ' + cell.r : '—';
  drawMarks();
});

function endDrag() {
  delete editor.dataset.moving;
  if (moving) endMove();
  if (box) {
    box = null;
    drawMarks();
  }
  if (!dragging) return;
  dragging = false;
  if (snapshot() !== editSnapshot) {
    pushEdit(editSnapshot);
    updateUndoButtons();
    if (rejectedDrag) scheduleRender();
  }
  editSnapshot = null;
}
editor.addEventListener('pointerup', endDrag);
editor.addEventListener('pointercancel', endDrag);
editor.addEventListener('pointerleave', () => {
  hoverPoint = null;
  el('cursorCell').textContent = '—';
  drawMarks();
});

document.addEventListener('keydown', event => {
  const target = event.target;
  const typing = typesText(target);
  if ((event.ctrlKey || event.metaKey) && !event.altKey) {
    if (typing) return;
    const key = event.key.toLowerCase();
    if (key === 'z') {
      event.preventDefault();
      if (event.shiftKey) redo();
      else undo();
    } else if (key === 'y') {
      event.preventDefault();
      redo();
    } else if (key === 'a') {
      event.preventDefault();
      selectAll();
    } else if (key === 'c' || key === 'x') {
      // The user may want to copy text of the page.
      if (!getSelection().isCollapsed || !copySelection()) return;
      event.preventDefault();
      if (key === 'x') eraseSelection();
    } else if (key === 'v' && copied) {
      event.preventDefault();
      pasteCopied();
    } else if (key === 'd') {
      event.preventDefault();
      duplicateSelection();
    }
    return;
  }
  if (typing || event.altKey) return;
  if (event.key === 'Escape') {
    if (draft) cancelDraft();
    else if (moving) endMove(true);
    else if (selection.length) {
      selection = [];
      updateSelectionPanel();
      drawMarks();
    }
  } else if (event.key === 'Enter' && draft && target.tagName !== 'BUTTON') {
    event.preventDefault();
    finishDraft();
  } else if (event.key === 'Delete' || event.key === 'Backspace') {
    if (draft) {
      event.preventDefault();
      if (draft.path.length) draft.path.pop();
      else draft = null;
      draftChanged();
    } else if (selection.length) {
      event.preventDefault();
      eraseSelection();
    }
  } else {
    const shortcuts = { s: 'select', c: 'component', t: 'trace', l: 'label', e: 'eraser', f: 'fill', h: 'pan' };
    const name = shortcuts[event.key.toLowerCase()];
    if (name && !event.ctrlKey && !event.metaKey) setTool(name);
  }
});

// ---- Controls ----

for (const button of document.querySelectorAll('.tool')) button.addEventListener('click', () => setTool(button.dataset.tool));
for (const button of document.querySelectorAll('[data-style]')) {
  button.addEventListener('click', () => { componentStyle = button.dataset.style; setChoice('style', componentStyle); });
}
for (const button of document.querySelectorAll('[data-end]')) {
  button.addEventListener('click', () => { traceEnd = button.dataset.end; setChoice('end', traceEnd); });
}
el('componentScale').addEventListener('input', drawMarks);
el('finishTrace').addEventListener('click', finishDraft);
el('cancelTrace').addEventListener('click', cancelDraft);

el('selectionLayer').addEventListener('change', event => {
  if (event.target.value === '') return;
  const layer = Number(event.target.value);
  if (selection.length) commit(() => selection.forEach(entry => moveToLayer(entry, layer)));
});
el('selectionStyle').addEventListener('change', event => {
  if (event.target.value !== '') editSelection(item => { item.style = event.target.value; });
});
el('selectionScale').addEventListener('change', event => {
  const scale = event.target.value === '' ? NaN : Number(event.target.value);
  if (scale > 0 && scale <= 10) editSelection(item => { item.scale = scale; });
  else updateSelectionPanel();
});
el('selectionBrightness').addEventListener('change', () => {
  const brightness = readBrightness('selectionBrightness');
  if (brightness !== null) editSelection(item => setBrightness(item, brightness));
  else updateSelectionPanel();
});
el('selectionLines').addEventListener('change', event => {
  const lines = event.target.value === '' ? NaN : Math.round(Number(event.target.value));
  if (lines >= 1 && lines <= 8) editSelection(item => { item.lines = lines; });
  else updateSelectionPanel();
});
// Only a trace that ends at a component can stop at its border, so
// the other selected traces keep their terminal pads.
el('selectionEnd').addEventListener('change', event => {
  if (event.target.value === '') return;
  const ending = endingTraces();
  editSelection(trace => { trace.hideTerminal = event.target.value === 'border' && ending.includes(trace); });
});
// A label needs text, so the field ignores text with only spaces.
el('selectionText').addEventListener('change', event => {
  const text = event.target.value.trim();
  if (text) editSelection(item => { item.text = text; });
  else updateSelectionPanel();
});
el('duplicateSelection').addEventListener('click', duplicateSelection);
el('deleteSelection').addEventListener('click', eraseSelection);

const labelEditor = el('labelEditor');
labelEditor.addEventListener('keydown', event => {
  if (event.key === 'Enter') {
    event.preventDefault();
    closeLabelEditor(true);
  } else if (event.key === 'Escape') {
    event.preventDefault();
    closeLabelEditor(false);
  }
});
labelEditor.addEventListener('blur', () => closeLabelEditor(true));

el('addLayer').addEventListener('click', addLayer);
el('raiseLayer').addEventListener('click', () => moveLayer(1));
el('lowerLayer').addEventListener('click', () => moveLayer(-1));
el('deleteLayer').addEventListener('click', deleteLayer);

// The layer fields change the current layer while the user edits them,
// and each edit becomes one undo step when the field's change event
// fires.
const layerFields = {
  layerName: (layer, input) => { layer.name = input.value; },
  layerColor: (layer, input) => { layer.color = input.value; },
  layerGlow: (layer, input) => { layer.glow = input.checked; },
  layerGlowStyle: (layer, input) => { layer.glowStyle = input.value; },
  layerGlowBlurRadius: (layer, input) => { layer.glowBlurRadius = Number(input.value); },
  layerGlowOpacity: (layer, input) => { layer.glowOpacity = Number(input.value); },
  // While the field is empty or not valid, the layer keeps its brightness.
  layerBrightness: layer => { setBrightness(layer, readBrightness('layerBrightness') ?? brightnessOf(layer)); }
};
for (const [id, apply] of Object.entries(layerFields)) {
  const input = el(id);
  input.addEventListener('focus', beginEdit);
  input.addEventListener('input', () => {
    if (editSnapshot === null) beginEdit();
    apply(doc.layers[currentLayer], input);
    drawingChanged();
  });
  input.addEventListener('change', () => {
    if (editSnapshot === null) beginEdit();
    apply(doc.layers[currentLayer], input);
    drawingChanged();
    endEdit();
    // A slider changes the field without giving it the focus.
    if (document.activeElement !== input) editSnapshot = null;
  });
  input.addEventListener('blur', () => { editSnapshot = null; });
}
// A value that is not valid gives way to the real one when the edit ends.
el('layerBrightness').addEventListener('change', () => { el('layerBrightness').value = brightnessOf(doc.layers[currentLayer]); });

el('undoButton').addEventListener('click', undo);
el('redoButton').addEventListener('click', redo);
el('clearButton').addEventListener('click', () => commit(() => {
  doc.components = [];
  doc.traces = [];
  doc.labels = [];
  draft = null;
}));
// Reset replaces the drawing and the settings with the default layout,
// except that it keeps only the default layout's bottom layer. It erases
// every component and trace and deletes the other layers. The whole reset
// becomes one undo step, which restores both the drawing and the settings.
el('resetButton').addEventListener('click', () => {
  if (draft) cancelDraft();
  const before = snapshot();
  const settingsBefore = settingsSnapshot();
  loadLayout({ ...defaultLayout, layers: defaultLayout.layers.slice(0, 1) });
  if (snapshot() === before && JSON.stringify(settingsSnapshot()) === JSON.stringify(settingsBefore)) return;
  pushUndo(before, settingsBefore);
  settingsChanged();
  drawingChanged();
});
el('showGuides').addEventListener('change', drawGuides);

form.addEventListener('submit', event => event.preventDefault());
form.addEventListener('input', event => { if (event.target.id !== 'colorPreset') settingsEdited(event.target); });
form.addEventListener('change', event => settingsEdited(event.target));
// The change event reaches the select before it bubbles to the form, so
// this listener applies the preset before settingsEdited reads the
// background. The colors of the settings and of the layers become one undo step. The preset's base and accent colors go to the bottom two
// layers, and to the other layers that had the same color as one of them.
el('colorPreset').addEventListener('change', event => {
  const preset = colorPresets.find(p => p.name === event.target.value);
  if (!preset) return;
  pushUndo(snapshot(), knownSettings);
  applyColorPreset(preset.name, { grid: 'gridColor', base: 'frameColor', accent: 'frameAccentColor' });
  knownSettings = settingsSnapshot();
  const [base, accent] = doc.layers.map(layer => layer.color.toLowerCase());
  doc.layers.forEach((layer, i) => {
    const color = layer.color.toLowerCase();
    if (i === 1 || (i > 1 && color === accent)) layer.color = preset.accent;
    else if (i === 0 || color === base) layer.color = preset.base;
  });
  drawingChanged();
});

el('dismissError').addEventListener('click', () => {
  dismissedError = el('drawingErrorText').textContent;
  refusal = null;
  el('drawingError').hidden = true;
});
el('dismissNotice').addEventListener('click', () => showNotice([]));
createOpenButton({
  // A landscape has more dots and layers than the editor can hold, and a void consists of
  // free traces, which the editor does not have.
  canOpen: generator => generator !== 'landscape' && generator !== 'void',
  open: async text => {
    const metadata = parseMetadata(text);
    if (!metadata) throw new Error('The editor cannot read the settings of this SVG.');
    await openMetadata(metadata, text);
  },
  setStatus: showOpenStatus
});

// ---- Zoom ----

// picture shows the rendered image below the SVG with the guides and the
// marks. The editor zooms that SVG by changing its viewBox. The left mouse
// button belongs to the tools, so the right and middle buttons, the
// space bar, and the pan tool pan the view. createZoom handles the
// right button itself.
const picture = createPicture(el('picture'), el('rendered'));
// leftPicture shows the version on the left of the divider.
const leftPicture = createPicture(el('leftPicture'), el('leftPicture').querySelector('img'));
const zoom = createZoom({
  viewport: editor,
  controlsParent: el('canvas'),
  spacePan: true,
  panWith: event => event.button === 1 || tool === 'pan',
  apply: visible => {
    view = visible;
    editor.setAttribute('viewBox', [visible.x, visible.y, visible.width, visible.height].join(' '));
    picture.place(visible);
    leftPicture.place(visible);
    drawGuides();
    // The width of a trace's mark depends on the zoom.
    drawMarks();
    positionLabelEditor();
  }
});

// ---- Versions ----

// versionStep is the undo step from before the user looked at the versions. The versions
// that the user shows after each other are one step.
let versionStep = null;
const versions = createVersions({
  page: 'editor',
  read: layoutText,
  shape: collectRequest,
  usual: defaultLayout,
  show: text => {
    const before = snapshot();
    const settingsBefore = settingsSnapshot();
    loadLayout(JSON.parse(text));
    if (!versionStep || undoStack.at(-1) !== versionStep) {
      pushUndo(before, settingsBefore);
      versionStep = undoStack.at(-1);
    }
    settingsChanged();
    drawingChanged();
  },
  request: async (text, signal) => ({ ...await responses.get(withView(text), signal), text }),
  forget: text => responses.forget(withView(text)),
  view: () => views.current(),
  views,
  showLeft: (body, sharpen) => leftPicture.show(views.image(body), () => {
    const { width, height } = JSON.parse(body.text);
    return pageBounds(width, height, body.design);
  }, sharpen),
  // The left picture has its own place in the view.
  layout: () => '',
  layers: [el('picture'), el('leftPicture')],
  setStatus
});

// ---- Start ----

// The page starts with the default layout, and then it applies the
// layout that the browser saved, if there is one. Fields that the saved
// layout lacks keep their default values.
loadLayout(defaultLayout);
panel.captureDefaults();
try {
  const saved = JSON.parse(localStorage.getItem(storageKey));
  if (saved && typeof saved === 'object') loadLayout(saved);
} catch (error) {
  // A missing or unreadable saved layout leaves the default layout.
}
// settingsChanged reads the grid geometry, which every later step
// needs, so it comes first.
settingsChanged();
setChoice('style', componentStyle);
setChoice('end', traceEnd);
setTool('component');
drawingChanged();

// The Open in editor button of a generator page passes the metadata of
// its design through local storage. The editor removes the metadata at
// once, so that a reload does not open the design again.
let passedMetadata = null;
try {
  passedMetadata = localStorage.getItem(editorImportKey);
  localStorage.removeItem(editorImportKey);
} catch (error) {
  passedMetadata = null;
}
if (passedMetadata) {
  const metadata = parseMetadata(passedMetadata);
  if (metadata) {
    openMetadata(metadata, passedMetadata, true).catch(error => showOpenStatus(error.message || 'Could not open the design.', error.name !== 'AbortError'));
  } else {
    showOpenStatus('The generator page passed a design that the editor cannot read.', true);
  }
}
