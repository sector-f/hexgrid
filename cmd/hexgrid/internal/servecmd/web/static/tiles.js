// syncTileInputs enables the inputs that the chosen background tiles use and
// disables the others. A page can lack some or all of the inputs.
export function syncTileInputs() {
  const menu = document.getElementById('backgroundTiles');
  if (!menu) return;
  const glowing = menu.value === 'shield' || menu.value === 'holo';
  const mosaic = menu.value === 'mosaic' || menu.value === 'regions';
  const enable = (id, enabled) => {
    const input = document.getElementById(id);
    if (input) input.disabled = !enabled;
  };
  for (const id of ['tileColor', 'tileVariation', 'tileScale']) enable(id, mosaic);
  enable('tileOpacity', glowing);
  // The other tiles give off no light.
  for (const id of ['Light.Panels', 'Light.Tiles', 'tileBrightness']) enable(id, glowing);
  enable('tileDamage', menu.value === 'holo');
  enable('tileSeed', mosaic || menu.value === 'holo');
}
