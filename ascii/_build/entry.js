// gitGraph だけを登録した Mermaid。ほかの図は入れない
import './shim.js';
import { createMermaid } from '@mermaid-js/mermaid-base';
import { gitGraph } from '@mermaid-js/diagram-gitgraph';
import { ascii } from '@mermaid-js/diagram-gitgraph/ascii';

const mermaid = createMermaid();
const ready = mermaid.registerPlugins([{ ...gitGraph, ascii }]);

// format は 'ascii' か 'svg'。結果は Go から読めるように gitmmdResult へ置く
globalThis.gitmmdRender = (src, format) => {
  globalThis.gitmmdResult = undefined;
  Promise.resolve(ready)
    .then(() => mermaid.prepare(src, { format }))
    .then(() => mermaid.renderSync(src, { format }))
    .then(
      (r) => (globalThis.gitmmdResult = JSON.stringify({ text: format === 'svg' ? r.svg : r.text })),
      (e) => (globalThis.gitmmdResult = JSON.stringify({ error: String(e?.message ?? e) })),
    );
};
