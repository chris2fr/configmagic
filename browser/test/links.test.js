'use strict';
const test = require('node:test');
const assert = require('node:assert');
const c = require('../links.js');

test('the project of a page', () => {
  const s = c.DEFAULTS;
  for (const [address, name] of [
    ['https://fossil.configmagic.com/essai/home', 'essai'], ['https://fossil.configmagic.com/essai', 'essai'],
    ['https://admin.configmagic.com/essai#server', 'essai'], ['https://console.configmagic.com/fossil~ann?x=1', 'fossil~ann'],
    ['https://fossil.configmagic.com/', ''], ['https://example.org/essai', ''], ['https://fossil.configmagic.com.evil.example/essai', ''],
    ['not an address', ''], ['https://fossil.configmagic.com/%3Cb%3E', ''],
  ]) assert.strictEqual(c.project(address, s), name, address);
});

test('addresses built from a name', () => {
  const s = c.DEFAULTS;
  assert.strictEqual(c.page('essai', 'reportlist', s), 'https://fossil.configmagic.com/essai/reportlist');
  assert.strictEqual(c.site('essai', 'admin', s), 'https://admin.configmagic.com/essai');
  assert.strictEqual(c.appLink('essai', s), 'configmagic://fossil.configmagic.com/essai');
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
