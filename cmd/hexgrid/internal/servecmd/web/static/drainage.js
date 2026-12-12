import { createGeneratorPage } from './generator.js';

createGeneratorPage({
  api: '/api/drainage/generate',
  filename: 'drainage.svg',
  presetInputs: { base: 'baseColor', accent: 'accentColor', grid: 'gridColor' }
});
