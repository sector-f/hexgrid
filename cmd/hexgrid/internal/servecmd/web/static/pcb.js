import { createGeneratorPage } from './generator.js';

createGeneratorPage({
  api: '/api/pcb/generate',
  filename: 'pcb.svg',
  presetInputs: { base: 'baseColor', accent: 'accentColor', grid: 'gridColor' }
});
