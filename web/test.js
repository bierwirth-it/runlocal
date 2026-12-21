'use strict';
// Aufruf: node web/test.js
const assert = require('assert');
const { buildTarget } = require('./site/redirect.js');

const ok = [
  ['/kunde-zeigen', '?nummer=70001', 'runlocal:kunde-zeigen?nummer=70001'],
  ['/kunde-zeigen/', '?nummer=70001', 'runlocal:kunde-zeigen?nummer=70001'],
  ['/Kunde-Zeigen', '', 'runlocal:kunde-zeigen'],
  ['/angebot-neu', '?kunde=5&betreff=Anfrage%2012', 'runlocal:angebot-neu?kunde=5&betreff=Anfrage%2012'],
];
for (const [p, s, want] of ok) assert.strictEqual(buildTarget(p, s), want, p + s);

const bad = ['/', '', '/a/b', '/../x', '/a%2Fb', '/a b', '/%E0%A4%A', '/' + 'a'.repeat(65), '/javascript:alert(1)'];
for (const p of bad) assert.strictEqual(buildTarget(p, ''), null, p);
assert.strictEqual(buildTarget('/a', '?' + 'x'.repeat(5000)), null, 'Länge');

console.log('web: alle Tests bestanden');
