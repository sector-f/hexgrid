import { generationMetadata } from './editorlink.js';

// createOpenButton runs the Open SVG button. When the user chooses a file, it calls
// open with the text of the file's generation metadata. If the file has none, or if
// the promise of open fails, it shows the error and the page stays as it is.
export function createOpenButton({ open, setStatus }) {
  const input = document.getElementById('openFile');
  document.getElementById('openButton').addEventListener('click', () => input.click());
  input.addEventListener('change', async () => {
    const file = input.files[0];
    // Without this, choosing the same file again would do nothing.
    input.value = '';
    if (!file) return;
    try {
      const metadata = generationMetadata(await file.text());
      if (!metadata) throw new Error('This file has no hexgrid settings. Only the SVGs of designs from the generators and the editor have them.');
      await open(metadata);
    } catch (error) {
      setStatus(error.message || 'Could not open the SVG.', true);
    }
  });
}
