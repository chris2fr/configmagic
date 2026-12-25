'use strict';
const test = require('node:test');
const assert = require('node:assert');
const c = require('../links.js');

test('the project of a page', () => {
  const s = c.DEFAULTS;
  for (const [address, name] of [
    ['https://hub.configmagic.com/f/essai/home', 'essai'], ['https://hub.configmagic.com/f/essai', 'essai'],
    ['https://hub.configmagic.com/admin/essai#server', 'essai'],
    ['https://hub.configmagic.com/admin/p/essai', 'essai'], ['https://hub.configmagic.com/admin/', ''], ['https://hub.configmagic.com/admin/access', ''], ['https://hub.configmagic.com/console/fossil~ann?x=1', 'fossil~ann'],
    ['https://hub.configmagic.com/', ''], ['https://example.org/essai', ''], ['https://hub.configmagic.com.evil.example/f/essai', ''],
    ['not an address', ''], ['https://hub.configmagic.com/f/%3Cb%3E', ''],
  ]) assert.strictEqual(c.project(address, s), name, address);
});

test('addresses built from a name', () => {
  const s = c.DEFAULTS;
  assert.strictEqual(c.page('essai', 'reportlist', s), 'https://hub.configmagic.com/f/essai/reportlist');
  assert.strictEqual(c.site('essai', 'admin', s), 'https://hub.configmagic.com/admin/essai');
  assert.strictEqual(c.appLink('essai', s), 'configmagic://hub.configmagic.com/f/essai');
  assert.strictEqual(c.appLink('essai', { fossil: 'http://localhost:8080/' }),
    'configmagic://clone?url=http%3A%2F%2Flocalhost%3A8080%2Fessai&name=essai');
  assert.strictEqual(c.page('../x', 'home', s), '');
  assert.strictEqual(c.site('essai', 'console', { console: '' }), '');
});

test('server addresses', () => {
  assert.strictEqual(c.base(' https://host.example/fossil '), 'https://host.example/fossil/');
  for (const bad of ['http://host.example', 'javascript:alert(1)', 'https://u:p@host.example', 'host.example', ''])
    assert.strictEqual(c.base(bad), '', bad);
});

test('the public list sits beside the hub’s projects', () => {
  const c = require('../links');
  assert.strictEqual(c.publicList(c.DEFAULTS), 'https://hub.configmagic.com/public/');
  assert.strictEqual(c.publicList({ fossil: 'https://own.example/' }), '');
});
