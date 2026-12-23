import { createGeneratorPage } from './generator.js';

createGeneratorPage({
  api: '/api/city/generate',
  filename: 'city.svg',
  presetInputs: { base: 'baseColor', accent: 'accentColor', grid: 'gridColor' }
});
