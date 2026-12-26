import { editorImportKey, generationMetadata } from './editorlink.js';

// passedDesignKey is the session storage key through which a page passes the
// generation metadata of an SVG to the page that can open it.
const passedDesignKey = 'hexgrid-open';

// passDesign goes to the page that can open the design of the metadata.
function passDesign(metadata) {
  const { generator } = JSON.parse(metadata);
  if (!document.querySelector(`a[href="/${CSS.escape(generator)}"]`)) {
    throw new Error(`This SVG comes from “${generator}”, which this version of hexgrid does not have.`);
  }
  if (generator === 'editor') localStorage.setItem(editorImportKey, metadata);
  else sessionStorage.setItem(passedDesignKey, metadata);
  location.href = '/' + generator;
}

// takePassedDesign returns the metadata that another page passed to this one, or
// null if there is none.
export function takePassedDesign() {
  try {
    const metadata = sessionStorage.getItem(passedDesignKey);
    sessionStorage.removeItem(passedDesignKey);
    return metadata;
  } catch (error) {
    return null;
  }
}

// createOpenButton runs the button that opens an SVG. When the user chooses a file, it
// calls open with the text of the file's generation metadata if canOpen returns true for
// the name of the generator that made it, and it goes to the page of that generator if
// not. If the file has no metadata, or if the promise of open fails, it shows the error
// and the page stays as it is.
export function createOpenButton({ open, canOpen, setStatus }) {
  const input = document.getElementById('openFile');
  document.getElementById('openButton').addEventListener('click', () => input.click());
  input.addEventListener('change', async () => {
    const file = input.files[0];
    // Without this, choosing the same file again would do nothing.
    input.value = '';
    if (!file) return;
    try {
      const metadata = generationMetadata(await file.text());
      if (!metadata) throw new Error('This file does not contain any hexgrid settings. You can open only SVGs that you saved from a hexgrid generator or from the editor.');
      if (canOpen(JSON.parse(metadata).generator)) await open(metadata);
      else passDesign(metadata);
    } catch (error) {
      setStatus(error.message || 'Could not open the SVG.', error.name !== 'AbortError');
    }
  });
}
