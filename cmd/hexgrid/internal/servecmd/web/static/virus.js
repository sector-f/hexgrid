import { createGeneratorPage } from './generator.js';

createGeneratorPage({
  api: '/api/virus/generate',
  filename: 'virus.svg',
  presetInputs: { base: 'baseColor', accent: 'accentColor', grid: 'gridColor' }
});
