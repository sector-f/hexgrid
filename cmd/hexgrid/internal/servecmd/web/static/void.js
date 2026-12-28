import { createGeneratorPage } from './generator.js';

createGeneratorPage({
  api: '/api/void/generate',
  filename: 'void.svg',
  presetInputs: { base: 'baseColor', accent: 'accentColor', grid: 'gridColor' },
  // Most lines of a void do not follow the lattice, so the editor cannot hold them.
  editor: false,
  syncControls: ({ value }) => {
    const kind = value('kind');
    document.getElementById('shape').disabled = kind === 'eclipse' || kind === 'rift';
    document.getElementById('ending').disabled = kind === 'eclipse' || kind === 'rift';
    document.getElementById('spill').disabled = Number(value('drain')) > 0;
    document.getElementById('breaches').disabled = kind === 'rift' || kind === 'nothing';
  }
});
