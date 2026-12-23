import { createGeneratorPage } from './generator.js';

createGeneratorPage({
  api: '/api/breakout/generate',
  filename: 'breakout.svg',
  presetInputs: { base: 'baseColor', accent: 'accentColor', grid: 'gridColor' }
});
