import { createGeneratorPage } from './generator.js';

createGeneratorPage({
  api: '/api/dendrite/generate',
  filename: 'dendrite.svg',
  presetInputs: { base: 'baseColor', accent: 'accentColor', grid: 'gridColor' },
  syncControls: ({ value }) => {
    // Stickiness applies only to aggregation, and reach applies only to
    // colonization.
    document.getElementById('stickiness').disabled = value('growth') !== 'aggregation';
    document.getElementById('reach').disabled = value('growth') !== 'colonization';
  }
});
