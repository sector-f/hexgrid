import { createGeneratorPage } from './generator.js';

createGeneratorPage({
  api: '/api/district/generate',
  filename: 'district.svg',
  presetInputs: { base: 'baseColor', accent: 'accentColor', grid: 'gridColor' }
});
