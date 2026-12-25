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
