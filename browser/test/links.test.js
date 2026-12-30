'use strict';
const test = require('node:test');
const assert = require('node:assert');
const c = require('../links.js');

test('the project of a page', () => {
  const s = c.DEFAULTS;
  for (const [address, name] of [
    ['https://configmagic.com/f/essai/home', 'essai'], ['https://configmagic.com/f/essai', 'essai'],
    ['https://configmagic.com/admin/essai#server', 'essai'],
    ['https://configmagic.com/admin/p/essai', 'essai'], ['https://configmagic.com/admin/', ''], ['https://configmagic.com/admin/access', ''], ['https://configmagic.com/p/fossil~ann/tickets?x=1', 'fossil~ann'], ['https://configmagic.com/hub/p/', ''],
    ['https://configmagic.com/', ''], ['https://example.org/essai', ''], ['https://configmagic.com.evil.example/f/essai', ''],
    ['not an address', ''], ['https://configmagic.com/f/%3Cb%3E', ''],
  ]) assert.strictEqual(c.project(address, s), name, address);
});

test('addresses built from a name', () => {
  const s = c.DEFAULTS;
  assert.strictEqual(c.page('essai', 'reportlist', s), 'https://configmagic.com/f/essai/reportlist');
  assert.strictEqual(c.site('essai', 'admin', s), 'https://configmagic.com/admin/essai');
  assert.strictEqual(c.appLink('essai', s), 'configmagic://configmagic.com/f/essai');
  assert.strictEqual(c.appLink('essai', { fossil: 'http://localhost:8080/' }),
    'configmagic://clone?url=http%3A%2F%2Flocalhost%3A8080%2Fessai&name=essai');
  assert.strictEqual(c.page('../x', 'home', s), '');
  assert.strictEqual(c.site('essai', 'admin', { admin: '' }), '');
});

test('server addresses', () => {
  assert.strictEqual(c.base(' https://host.example/fossil '), 'https://host.example/fossil/');
  for (const bad of ['http://host.example', 'javascript:alert(1)', 'https://u:p@host.example', 'host.example', ''])
    assert.strictEqual(c.base(bad), '', bad);
});

test('the public list sits beside the hub’s projects', () => {
  const c = require('../links');
  assert.strictEqual(c.hub(c.DEFAULTS), 'https://configmagic.com/');
  assert.strictEqual(c.hub({ fossil: 'https://own.example/' }), 'https://own.example/');
});

test('a saved former address is read as today\'s', () => {
  assert.equal(c.today('fossil', 'https://hub.configmagic.com/f/'), 'https://configmagic.com/f/');
  assert.equal(c.today('fossil', 'https://fossil.configmagic.com/'), 'https://configmagic.com/f/');
  assert.equal(c.today('admin', 'https://admin.configmagic.com/'), 'https://configmagic.com/admin/');
  assert.equal(c.today('fossil', 'https://hub.configmagic.com.example.org/'), 'https://hub.configmagic.com.example.org/');
  assert.equal(c.today('admin', ''), '');
});
