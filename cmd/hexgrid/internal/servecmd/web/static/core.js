import { createGeneratorPage } from './generator.js';

createGeneratorPage({
  api: '/api/core/generate',
  filename: 'core.svg',
  presetInputs: { base: 'baseColor', accent: 'accentColor', grid: 'gridColor' }
});
