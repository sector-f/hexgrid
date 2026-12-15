import { createGeneratorPage } from './generator.js';

createGeneratorPage({
  api: '/api/hive/generate',
  filename: 'hive.svg',
  // The hive has no background grid, so the presets fill in only the
  // cluster and infection colors.
  presetInputs: { base: 'baseColor', accent: 'accentColor' },
  syncControls: ({ checked, number }) => {
    const traces = checked('traces');
    document.getElementById('ribbonTraces').disabled = !traces;
    document.getElementById('ribbonLines').disabled = !traces;
    document.getElementById('infectionFraction').disabled = number('infectedClusters') === 0;
    document.getElementById('honeyFill').disabled = number('honeyWeight') === 0;
    document.getElementById('fringeRings').disabled = number('honeyWeight') === 0;
  }
});
