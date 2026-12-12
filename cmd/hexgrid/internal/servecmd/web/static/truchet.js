import { createGeneratorPage } from './generator.js';

createGeneratorPage({
  api: '/api/truchet/generate',
  filename: 'truchet.svg',
  presetInputs: { base: 'baseColor', accent: 'accentColor', grid: 'gridColor' }
});
