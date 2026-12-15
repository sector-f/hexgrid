import { createGeneratorPage } from './generator.js';

createGeneratorPage({
  api: '/api/landscape/generate',
  filename: 'landscape.svg',
  // The presets fill in only the land and water colors, because a preset
  // has no sky or sun color.
  presetInputs: { base: 'landColor', accent: 'waterColor' },
  // A landscape has more dots and layers than the editor can hold.
  editor: false,
  syncControls: ({ number, checked }) => {
    // The camera must stand inside the world, so the limits of its
    // position follow the size of the world.
    const cameraX = document.getElementById('cameraX');
    const cameraY = document.getElementById('cameraY');
    cameraX.min = -number('worldWidth') / 2;
    cameraX.max = number('worldWidth') / 2;
    cameraY.min = -number('worldHeight') / 2;
    cameraY.max = number('worldHeight') / 2;

    const glow = checked('landGlow') || checked('waterGlow') || checked('skyGlow') || checked('sunGlow');
    document.getElementById('glowBlurRadius').disabled = !glow;
    document.getElementById('glowOpacity').disabled = !glow;
  }
});
