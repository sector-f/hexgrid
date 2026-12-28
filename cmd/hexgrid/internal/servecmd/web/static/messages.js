// fetchFromServer calls fetch. If the page cannot reach the server, the browser's error
// says only "Failed to fetch", so the promise fails with a clearer one, whose unreachable
// field is true.
export async function fetchFromServer(path, options) {
  try {
    return await fetch(path, options);
  } catch (error) {
    if (error.name === 'AbortError') throw error;
    throw Object.assign(new Error('The page cannot reach the server. Check that hexgrid serve is still running.'), { unreachable: true });
  }
}

// serverError returns the error that a response of the server describes, as sentences.
// The server writes its errors in the style of Go, which starts them with a small letter,
// leaves out the period, and puts the advice after a semicolon. fallback is the message
// for a response without an error.
export function serverError(body, fallback) {
  const text = String(body?.error || fallback);
  // The names in quotation marks come from the user, so they stay as they are.
  const parts = text.split(/("[^"]*")/).map((part, i) =>
    i % 2 ? part : part.replace(/; ([a-z])/g, (_, letter) => '. ' + letter.toUpperCase()));
  const sentences = parts.join('').replace(/^[a-z]/, letter => letter.toUpperCase());
  return sentences + (/[.!?]$/.test(sentences) ? '' : '.');
}
