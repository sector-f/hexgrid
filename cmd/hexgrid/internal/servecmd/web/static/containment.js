import { createGeneratorPage } from './generator.js';

createGeneratorPage({
  api: '/api/containment/generate',
  filename: 'containment.svg',
  presetInputs: { base: 'baseColor', accent: 'accentColor', second: 'secondColor', grid: 'gridColor' }
});
