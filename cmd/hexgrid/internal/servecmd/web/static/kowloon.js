import { createGeneratorPage } from './generator.js';

createGeneratorPage({
  api: '/api/kowloon/generate',
  filename: 'kowloon.svg',
  presetInputs: { base: 'baseColor', accent: 'accentColor', second: 'secondColor', third: 'thirdColor', lamp: 'lampColor', grid: 'gridColor' }
});
