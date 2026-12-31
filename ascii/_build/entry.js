// gitGraph だけを登録した Mermaid。ほかの図は入れない
import './shim.js';
import { createMermaid } from '@mermaid-js/mermaid-base';
import { gitGraph } from '@mermaid-js/diagram-gitgraph';
import { ascii } from '@mermaid-js/diagram-gitgraph/ascii';

const mermaid = createMermaid();
const ready = mermaid.registerPlugins([{ ...gitGraph, ascii }]);

// 結果は Go から読めるように gitmmdResult へ置く
globalThis.gitmmdRender = (src) => {
  globalThis.gitmmdResult = undefined;
  Promise.resolve(ready)
    .then(() => mermaid.render('g', src, { format: 'ascii' }))
    .then(
      (r) => (globalThis.gitmmdResult = JSON.stringify({ text: r.text })),
      (e) => (globalThis.gitmmdResult = JSON.stringify({ error: String(e?.message ?? e) })),
    );
};
