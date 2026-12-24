import { createGeneratorPage } from './generator.js';

createGeneratorPage({
  api: '/api/console/generate',
  filename: 'console.svg',
  presetInputs: { base: 'baseColor', accent: 'accentColor', grid: 'gridColor' }
});
