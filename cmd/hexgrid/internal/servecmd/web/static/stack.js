import { createGeneratorPage } from './generator.js';

createGeneratorPage({
  api: '/api/stack/generate',
  filename: 'stack.svg',
  presetInputs: { base: 'baseColor', accent: 'accentColor', grid: 'gridColor' }
});
