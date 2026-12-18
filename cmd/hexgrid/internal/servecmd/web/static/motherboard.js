import { createGeneratorPage } from './generator.js';

createGeneratorPage({
  api: '/api/motherboard/generate',
  filename: 'motherboard.svg',
  presetInputs: { base: ['baseColor', 'fillerColor'], accent: 'accentColor', grid: 'gridColor' }
});
