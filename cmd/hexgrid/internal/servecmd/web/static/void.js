import { createGeneratorPage } from './generator.js';

// show shows the setting with the given id, or hides it if it has no effect.
function show(id, hasEffect) {
  const input = document.getElementById(id);
  input.disabled = !hasEffect;
  input.closest('.field').hidden = !hasEffect;
}

// The traces are straight only if the lattice has a direction that is parallel to them.
const orientations = { top: 'flat', bottom: 'flat', left: 'pointy', right: 'pointy' };

function syncOrientationHint(from, orientation) {
  const best = orientations[from];
  const hint = document.getElementById('orientationHint');
  hint.hidden = best === undefined || best === orientation;
  const menu = document.getElementById('orientation');
  const label = [...menu.options].find(option => option.value === best)?.textContent;
  hint.textContent = hint.hidden ? '' : `The traces zigzag with this hexagon orientation. For straight ones, set it to “${label}”.`;
}

// Traces from the void can lose their power only on the way away from it.
function syncDrainFrom(fromVoid) {
  const menu = document.getElementById('drainFrom');
  const option = name => [...menu.options].find(option => option.value === name);
  option('void').hidden = fromVoid;
  option('edge').textContent = fromVoid ? 'Away from the void' : 'Away from the edge';
  if (fromVoid && menu.value === 'void') menu.value = 'edge';
}

createGeneratorPage({
  api: '/api/void/generate',
  filename: 'void.svg',
  presetInputs: { base: ['baseColor', 'deadColor'], accent: 'accentColor', grid: 'gridColor' },
  // The generator draws every line of a void as a free trace, which can bend anywhere and
  // change color along the way. The editor holds only traces between cells of the lattice.
  editor: false,
  syncControls: ({ value }) => {
    const kind = value('kind');
    // The seed can choose any contents except for a board without a void.
    const can = contents => kind === contents || kind === 'auto';
    const hasVoid = kind !== 'full';
    const fromVoid = value('from') === 'void';
    show('shape', can('nothing'));
    show('ending', can('nothing'));
    show('breaches', can('eclipse') && !fromVoid);
    show('position', hasVoid);
    show('size', hasVoid);
    // The traces around an empty shape can end right at its edge.
    const endAtEdge = value('ending') === 'cut' || value('from') !== 'edges';
    show('moat', hasVoid && !fromVoid && !(kind === 'nothing' && endAtEdge));

    show('sides', value('from') !== 'edges' && !fromVoid);
    show('fill', fromVoid);
    syncOrientationHint(value('from'), value('orientation'));

    syncDrainFrom(fromVoid);
    const fails = value('drainFrom') !== 'none';
    show('drain', fails);
    show('deadColor', fails);
    // The color marks the failure near the void, so it cannot show the light of the void too.
    show('spill', hasVoid && value('drainFrom') !== 'void');
  }
});
