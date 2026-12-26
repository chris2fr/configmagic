// The part without VS Code, against the real program: CONFIGMAGIC=/path/to/configmagic node --test test/*.test.js
'use strict';
const test = require('node:test');
const assert = require('node:assert');
const fs = require('fs');
const os = require('os');
const path = require('path');
const cm = require('../fossil');

test('addresses and names', () => {
  assert.ok(cm.isServerAddress('https://fossil.example.org/essai'));
  for (const bad of ['http://a.example.org/r', 'https://u:p@a.example.org/r', '--help', '']) assert.ok(!cm.isServerAddress(bad), bad);
  assert.strictEqual(cm.nameFor('https://hub.configmagic.com/f/hub/'), 'configmagic.com_hub');
  assert.strictEqual(cm.nameFor('https://fossil.example.org/equipe/plan.fossil'), 'plan');
  assert.strictEqual(cm.asPath('-x'), './-x');
  assert.deepStrictEqual(cm.parseChanges('EDITED     a b.txt\nRENAMED    old  ->  new\nMERGED_WITH abc\n'), [{ path: 'a b.txt', kind: 'modified' }, { path: 'new', kind: 'renamed' }]);
});

const program = process.env.CONFIGMAGIC;

test('a checkout', { skip: !program && 'set CONFIGMAGIC' }, async () => {
  const home = fs.mkdtempSync(path.join(os.tmpdir(), 'cmx-'));
  process.env.HOME = process.env.USERPROFILE = home;
  process.env.CONFIGMAGIC_HOME = path.join(home, 'cm');
  process.env.FOSSIL_USER = 'tester';
  const root = cm.checkoutOf(await cm.run(program, ['init', 'essai'], home));
  assert.strictEqual(cm.findRoot(path.join(root, 'deeper', 'still')), root);
  fs.mkdirSync(path.join(root, 'sous'));
  fs.writeFileSync(path.join(root, 'sous', 'é plan.txt'), 'un\n');
  fs.writeFileSync(path.join(root, 'a.txt'), 'a\n');
  let s = await cm.status(program, root);
  assert.strictEqual(s.branch, 'trunk');
  assert.ok(s.files.every((f) => f.kind === 'new') && s.files.some((f) => f.path === 'sous/é plan.txt'), JSON.stringify(s.files));
  await cm.run(program, ['commit', '-m', '-first'], root);
  assert.deepStrictEqual((await cm.status(program, root)).files, []);
  fs.appendFileSync(path.join(root, 'sous', 'é plan.txt'), 'deux\n');
  fs.rmSync(path.join(root, 'a.txt'));
  s = await cm.status(program, path.join(root));
  assert.deepStrictEqual(s.files.map((f) => f.kind + ' ' + f.path).sort(), ['deleted a.txt', 'modified sous/é plan.txt']);
  assert.strictEqual(await cm.run(program, ['fossil', 'cat', 'sous/é plan.txt'], root), 'un\n');
  fs.writeFileSync(path.join(root, 'b.txt'), 'password = hunter2hunter2\n');
  await assert.rejects(cm.run(program, ['commit', '-m', 'x'], root), /possible secrets[\s\S]*b\.txt/);
  await assert.rejects(cm.run(path.join(home, 'absent'), ['list'], root), (e) => e.missing);
});

test('autosyncOn reads the setting', () => {
  assert.strictEqual(require('../fossil').autosyncOn('autosync             (local)   off\n'), false);
  assert.strictEqual(require('../fossil').autosyncOn('autosync             (local)   on\nautosync-tries  1\n'), true);
  assert.strictEqual(require('../fossil').autosyncOn('nothing'), undefined);
});
