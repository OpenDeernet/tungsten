// Reports how much of src/ the tests ran, line by line:
//
//   E2E_COVERAGE=1 npx playwright test && node e2e/coverage.mjs [--lines] [--min 60]
//
// Playwright's Chromium records which parts of app.js ran. A build with a
// source map, into a folder of its own, leads those back to src/; its
// app.js has to be the one the panel serves.

import { execSync } from 'node:child_process';
import { mkdtempSync, readdirSync, readFileSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';

const ui = join(import.meta.dirname, '..');
const records = join(ui, 'test-results-coverage');
const out = mkdtempSync(join(tmpdir(), 'panel-coverage-'));
execSync(`npx vite build --sourcemap hidden --outDir "${out}" --emptyOutDir --logLevel error`, { cwd: ui, stdio: 'inherit' });
const code = readFileSync(join(out, 'app.js'), 'utf8');
const map = JSON.parse(readFileSync(join(out, 'app.js.map'), 'utf8'));
rmSync(out, { recursive: true });
if (code !== readFileSync(join(ui, '..', 'dist', 'app.js'), 'utf8')) {
    console.error('admin/dist is not a build of this source: run npm run build, restart the panel and the tests.');
    process.exit(1);
}

// What ran in any test, for each character of app.js.
const ran = new Uint8Array(code.length);
for (const file of readdirSync(records)) {
    for (const functions of JSON.parse(readFileSync(join(records, file), 'utf8'))) {
        const once = new Uint8Array(code.length);
        // Outer ranges first: an inner one says more about its own part.
        const ranges = functions.flatMap((f) => f.ranges).sort((a, b) => a.startOffset - b.startOffset || b.endOffset - a.endOffset);
        for (const r of ranges) once.fill(r.count > 0 ? 1 : 0, r.startOffset, r.endOffset);
        for (let i = 0; i < ran.length; i++) ran[i] |= once[i];
    }
}

const digits = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/';
function* numbers(segment) {
    let value = 0;
    let shift = 0;
    for (const ch of segment) {
        const d = digits.indexOf(ch);
        value += (d & 31) << shift;
        shift += 5;
        if (d & 32) continue;
        yield value & 1 ? -(value >> 1) : value >> 1;
        value = shift = 0;
    }
}

// A source line counts when app.js has code for it, and as run when any of
// that code ran.
const files = new Map();
let source = 0;
let line = 0;
let offset = 0;
const starts = code.split('\n').map((l) => [offset, (offset += l.length + 1)][0]);
map.mappings.split(';').forEach((segments, generated) => {
    let column = 0;
    for (const segment of segments ? segments.split(',') : []) {
        const [dc, ds, dl] = [...numbers(segment)];
        column += dc;
        if (ds === undefined) continue;
        source += ds;
        line += dl;
        const name = map.sources[source].replace(/^.*?src\//, 'src/');
        if (!map.sources[source].includes('src/') || map.sources[source].includes('node_modules')) continue;
        const lines = files.get(name) ?? files.set(name, new Map()).get(name);
        lines.set(line + 1, (lines.get(line + 1) ?? 0) | ran[starts[generated] + column]);
    }
});

const missing = (lines) => {
    const list = [...lines].filter(([, hit]) => !hit).map(([n]) => n).sort((a, b) => a - b);
    const groups = [];
    for (const n of list) {
        const last = groups.at(-1);
        if (last && n - last[1] <= 2) last[1] = n;
        else groups.push([n, n]);
    }
    return groups.map(([a, b]) => (a === b ? a : `${a}-${b}`)).join(' ');
};
let hit = 0;
let total = 0;
for (const [name, lines] of [...files].sort()) {
    const n = [...lines.values()].filter(Boolean).length;
    hit += n;
    total += lines.size;
    console.log(`${((100 * n) / lines.size).toFixed(0).padStart(4)}%  ${name}${process.argv.includes('--lines') ? `  ${missing(lines)}` : ''}`);
}
const percent = (100 * hit) / total;
console.log(`UI lines run by the browser tests: ${percent.toFixed(1)}% (${hit} of ${total})`);
const min = Number(process.argv[process.argv.indexOf('--min') + 1]);
if (process.argv.includes('--min') && percent < min) {
    console.error(`Fewer than ${min}%.`);
    process.exit(1);
}
