// createGallery shows the examples of a generator. A click on one calls open with the
// metadata of its SVG, as JSON text.
export async function createGallery({ generator, open, setStatus }) {
  const list = document.getElementById('examples');
  let examples = [];
  try {
    const response = await fetch(`/api/${generator}/examples`);
    if (!response.ok) throw new Error();
    examples = await response.json();
  } catch (error) {
    list.textContent = 'Could not load the examples.';
    return;
  }
  if (!examples.length) {
    list.closest('.section').hidden = true;
    return;
  }
  list.replaceChildren(...examples.map(example => {
    const button = document.createElement('button');
    button.type = 'button';
    button.className = 'example';
    const image = document.createElement('img');
    // Only the pictures that the user scrolls to load.
    image.loading = 'lazy';
    image.src = `/examples/${generator}/${example.name}.jpg`;
    image.alt = '';
    const title = document.createElement('span');
    title.textContent = example.title;
    button.append(image, title);
    button.addEventListener('click', async () => {
      try {
        await open(example.metadata);
      } catch (error) {
        setStatus(error.message || 'Could not open the example.', true);
      }
    });
    return button;
  }));
}
