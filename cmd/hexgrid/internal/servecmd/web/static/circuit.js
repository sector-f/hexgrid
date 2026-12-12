import { createGeneratorPage } from './generator.js';

createGeneratorPage({
  api: '/api/circuit/generate',
  filename: 'circuit_motif.svg',
  presetInputs: { base: 'color', accent: 'fontColor', grid: 'gridColor' },
  syncControls: ({ checked }) => {
    document.getElementById('routingPitch').disabled = checked('autoRoutingPitch');
    const labelsEnabled = checked('showLabels');
    for (const id of ['labelFont', 'labelFontSize', 'labelProbability', 'labelDistance', 'labelInsideComponents', 'fontColorSpecified']) {
      document.getElementById(id).disabled = !labelsEnabled;
    }
    document.getElementById('fontColor').disabled = !labelsEnabled || !checked('fontColorSpecified');
  }
});
