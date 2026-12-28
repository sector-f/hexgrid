import { createGeneratorPage } from './generator.js';

createGeneratorPage({
  api: '/api/void/generate',
  filename: 'void.svg',
  presetInputs: { base: 'baseColor', accent: 'accentColor', grid: 'gridColor' },
  // The generator draws every line of a void as a free trace, which can bend anywhere and
  // change color along the way. The editor holds only traces between cells of the lattice.
  editor: false,
  syncControls: ({ value }) => {
    const kind = value('kind');
    document.getElementById('shape').disabled = kind === 'eclipse' || kind === 'rift';
    document.getElementById('ending').disabled = kind === 'eclipse' || kind === 'rift';
    document.getElementById('spill').disabled = Number(value('drain')) > 0;
    document.getElementById('breaches').disabled = kind === 'rift' || kind === 'nothing';
  }
});
