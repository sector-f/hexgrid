import { createGeneratorPage } from './generator.js';

createGeneratorPage({
  api: '/api/contour/generate',
  filename: 'contour.svg',
  // The contour map has no background grid, so the presets fill in only the
  // land and water colors.
  presetInputs: { base: 'baseColor', accent: 'accentColor' },
  // Each input is enabled only if the chosen styles use it.
  syncControls: ({ value, number }) => {
    const land = value('landStyle');
    const water = value('waterStyle');
    const landLines = land === 'contours';
    const waterLines = water === 'contours' || water === 'rings';
    const lines = landLines || waterLines;
    const enable = (id, enabled) => { document.getElementById(id).disabled = !enabled; };

    enable('riverStyle', number('riverArea') > 0);
    enable('contourLevels', landLines || water !== 'rings');
    enable('indexEvery', lines);
    enable('contourLines', lines);
    enable('indexLines', lines && number('indexEvery') > 0);
    enable('waterInterval', water !== 'rings');
    enable('waterLines', waterLines);
    enable('halftoneLevels', land === 'halftone');
    enable('hillshadeRelief', land === 'hillshade');
    enable('traceStrokeWidth', lines);
    enable('traceSpacing', lines);
  }
});
