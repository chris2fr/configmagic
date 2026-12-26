// What the extension asks of the `configmagic` program, and how its answers are read.
// Nothing here needs VS Code, so that it can be tested against the real program.
'use strict';
const { execFile } = require('child_process');
const fs = require('fs');
const path = require('path');

/** The folder of the checkout that holds dir, or "" when dir is in none. */
function findRoot(dir) {
  for (let d = path.resolve(dir); ; d = path.dirname(d)) {
    if (['.fslckout', '_FOSSIL_'].some((f) => fs.existsSync(path.join(d, f)))) return d;
    if (path.dirname(d) === d) return '';
  }
}

/** Runs the program in cwd; never through a shell, and with nothing to type into. */
function run(program, args, cwd) {
  return new Promise((resolve, reject) => {
    const child = execFile(program, args, { cwd, maxBuffer: 20 << 20, timeout: 10 * 60 * 1000, windowsHide: true, encoding: 'utf8' },
      (error, stdout, stderr) => {
        if (!error) return resolve(stdout);
        const said = (stderr || stdout || error.message).replace(/^configmagic: /, '').trim();
        const failure = new Error(said);
        failure.missing = error.code === 'ENOENT';
        reject(failure);
      });
    child.stdin.end(); // a question for a password fails at once, instead of waiting
  });
}

const KINDS = { EDITED: 'modified', CHANGED: 'modified', UPDATED_BY_MERGE: 'modified', UPDATED_BY_INTEGRATE: 'modified', EXECUTABLE: 'modified', SYMLINK: 'modified', UNEXEC: 'modified', UNLINK: 'modified', ADDED: 'added', ADDED_BY_MERGE: 'added', ADDED_BY_INTEGRATE: 'added', DELETED: 'deleted', MISSING: 'deleted', RENAMED: 'renamed', CONFLICT: 'conflict', MERGED_WITH: null, CHERRYPICK: null, BACKOUT: null, INTEGRATE: null };

/** Lines of `fossil changes`: a word in capitals, spaces, a path from the checkout's root. */
function parseChanges(text) {
  const out = [];
  for (const line of text.split(/\r?\n/)) {
    const m = /^([A-Z_]+)\s+(.+)$/.exec(line);
    if (!m || KINDS[m[1]] === null) continue;
    // a renamed file is shown as "old  ->  new"
    const name = m[2].includes('  ->  ') ? m[2].split('  ->  ')[1] : m[2];
    out.push({ path: name, kind: KINDS[m[1]] || 'modified' });
  }
  return out;
}

const lines = (text) => text.split(/\r?\n/).filter((l) => l !== '');

/** Changed and untracked files, and the branch, of the checkout at root. */
async function status(program, root) {
  const [changes, extras, branches] = await Promise.all([
    run(program, ['fossil', 'changes', '--abs-paths'], root),
    run(program, ['fossil', 'extras', '--abs-paths'], root),
    run(program, ['branch'], root),
  ]);
  const list = parseBranches(branches);
  return {
    files: parseChanges(changes).concat(lines(extras).map((p) => ({ path: p, kind: 'new' }))),
    branch: (list.find((b) => b.current) || {}).name || '',
    branches: list,
  };
}

function parseBranches(text) {
  return lines(text).map((l) => ({ name: l.slice(2).trim(), current: l.startsWith('* ') })).filter((b) => b.name);
}

/** A name that the program cannot take for an option. */
const asPath = (name) => (name.startsWith('-') ? './' + name : name);

/** A server address worth handing over: plain https, without a name or password in it. */
function isServerAddress(text) {
  try {
    const u = new URL(text);
    return u.protocol === 'https:' && !u.username && !u.password;
  } catch (e) {
    return false;
  }
}

/** The project name an address suggests. */
function nameFor(address) {
  const u = new URL(address);
  // every hub has a project of its own called "hub": its copy is named after the hub as well
  if (/\/f\/hub(\.fossil)?\/*$/.test(u.pathname)) return u.hostname.replace(/^(hub|fossil)\.(?=configmagic\.com$)/, '') + '_hub';
  const last = u.pathname.split('/').filter(Boolean).pop() || u.hostname.split('.')[0];
  return last.replace(/\.fossil$/, '').replace(/[^A-Za-z0-9._-]/g, '-');
}

const isProjectName = (name) => /^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$/.test(name);

/** The folder named by "checkout: ..." after clone or init. */
function checkoutOf(output) {
  const m = /^\s*checkout: (.+)$/m.exec(output);
  return m ? m[1].trim() : '';
}

/** The address the interface prints when it starts: this computer only, with its token. */
function guiAddress(output) {
  const m = /^ConfigMagic GUI: (http:\/\/127\.0\.0\.1:\d+\/\?t=[0-9a-f]+&embed=1)\s*$/m.exec(output);
  return m ? m[1] : '';
}

/** The tab's own page: the interface in a frame, and the addresses it asks to have opened. */
function framePage(address) {
  // the address may go through the editor's proxy, under a path: the rules speak of its origin
  const { origin } = new URL(address);
  const nonce = require('crypto').randomBytes(16).toString('hex');
  const attr = (s) => s.replace(/&/g, '&amp;').replace(/"/g, '&quot;').replace(/</g, '&lt;');
  return `<!doctype html><html><head><meta charset="utf-8">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'; frame-src ${attr(origin)}; style-src 'unsafe-inline'; script-src 'nonce-${nonce}'">
<style>html,body{margin:0;padding:0;height:100%;overflow:hidden}iframe{border:0;width:100%;height:100%;background:#fff}</style></head>
<body><iframe src="${attr(address)}" allow="clipboard-read; clipboard-write"></iframe>
<script nonce="${nonce}">const editor = acquireVsCodeApi();
addEventListener('message', (e) => { if (e.origin === ${JSON.stringify(origin)} && e.data && typeof e.data.configmagicOpen === 'string') editor.postMessage({ open: e.data.configmagicOpen }); });</script>
</body></html>`;
}

/** Whether "settings autosync" says on; undefined when it says neither. */
function autosyncOn(said) {
  const line = String(said).split('\n').find((l) => /^autosync\s/.test(l));
  if (!line) return undefined;
  const value = line.trim().split(/\s+/).pop().toLowerCase();
  if (['on', '1', 'true', 'all', 'pullonly'].includes(value)) return true;
  return ['off', '0', 'false'].includes(value) || /^autosync$/.test(line.trim()) ? false : undefined;
}

module.exports = { autosyncOn, framePage, guiAddress, findRoot, run, parseChanges, parseBranches, status, asPath, isServerAddress, nameFor, isProjectName, checkoutOf };
