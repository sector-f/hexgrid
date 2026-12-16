import { createGeneratorPage } from './generator.js';

createGeneratorPage({
  api: '/api/pulse/generate',
  filename: 'pulse.svg',
  presetInputs: { base: 'baseColor', accent: 'accentColor', grid: 'gridColor' }
});
