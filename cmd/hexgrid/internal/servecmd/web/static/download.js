import { fetchFromServer, serverError } from './messages.js';

// svgBlob returns the file of an SVG.
export function svgBlob(svg) {
  return new Blob([svg], { type: 'image/svg+xml;charset=utf-8' });
}

// jpegBlob returns the JPEG file that the server sent in base64.
export function jpegBlob(image) {
  return new Blob([Uint8Array.from(atob(image), c => c.charCodeAt(0))], { type: 'image/jpeg' });
}

// fetchFile sends data to the server and returns the promise of the file that it answers
// with.
export async function fetchFile(path, data, type, signal) {
  const response = await fetchFromServer(path, { method: 'POST', headers: { 'Content-Type': type }, body: data, signal });
  if (!response.ok) throw new Error(serverError(await response.json(), 'The server could not render the picture.'));
  return response.blob();
}

// download saves a file on the user's computer.
export function download(blob, filename) {
  const url = URL.createObjectURL(blob);
  const link = document.createElement('a');
  link.href = url;
  link.download = filename;
  document.body.appendChild(link);
  link.click();
  link.remove();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}
