import { createGeneratorPage } from './generator.js';

createGeneratorPage({
  api: '/api/fault/generate',
  filename: 'fault.svg',
  presetInputs: { base: 'baseColor', accent: 'accentColor', grid: 'gridColor' }
});
