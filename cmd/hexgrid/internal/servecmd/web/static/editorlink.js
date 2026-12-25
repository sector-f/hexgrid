// editorImportKey is the local storage key through which a generator page
// passes the generation metadata of its design to the editor. The editor
// reads the key and removes it when it starts.
export const editorImportKey = 'hexgrid-editor-import';

// generationMetadata returns the generation metadata of an SVG that a generator
// made, as JSON text, or null if the SVG has none.
export function generationMetadata(svg) {
  const parsed = new DOMParser().parseFromString(svg, 'image/svg+xml');
  return parsed.querySelector('metadata[id="hexgrid-generation"]')?.textContent ?? null;
}

// openInEditor opens the editor in a new tab with the design of an SVG
// that a generator made. A new tab keeps the generator page and its
// settings as they are. The editor regenerates the design from the SVG's
// generation metadata, as it does when it opens a saved SVG. openInEditor
// throws an error if the SVG has no generation metadata or if the browser
// blocks local storage.
export function openInEditor(svg) {
  const metadata = generationMetadata(svg);
  if (!metadata) throw new Error('This SVG has no generation metadata, so the editor cannot open it.');
  try {
    localStorage.setItem(editorImportKey, metadata);
  } catch (error) {
    throw new Error('The browser blocks local storage, so this page cannot pass the design to the editor. Save the SVG and open it in the editor instead.');
  }
  window.open('/editor', '_blank', 'noopener');
}
