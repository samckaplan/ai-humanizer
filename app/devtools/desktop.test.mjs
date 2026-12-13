import test from 'node:test';
import assert from 'node:assert/strict';
import { createRequire } from 'node:module';
import fs from 'node:fs';
const require = createRequire(import.meta.url);

test('native window only permits its private backend origin', () => {
  const { allowedNavigation } = require('../desktop/policy.cjs');
  const origin = 'http://127.0.0.1:47715';
  for (const url of [origin+'/',origin+'/?lang=en',origin+'/app/status']) assert.ok(allowedNavigation(url,origin));
  for (const url of ['https://example.com',origin+'.evil.test/','file:///etc/passwd','javascript:alert(1)','http://127.0.0.1:47716/','http://user:pass@127.0.0.1:47715/']) assert.equal(allowedNavigation(url,origin),false);
});

test('desktop launches backend without browser; model remains explicit opt in', () => {
  const main=fs.readFileSync(new URL('../desktop/main.cjs',import.meta.url),'utf8');
  assert.match(main,/new BrowserWindow/);
  assert.match(main,/'--no-browser'/);
  assert.match(main,/'--exit-on-stdin-close'/);
  assert.doesNotMatch(main,/\/app\/setup|external-api-key|--engine/);
  assert.match(main,/info\.pid === child\.pid && info\.ollama_only === true/);
  assert.match(main,/nodeIntegration: false/);
  assert.match(main,/sandbox: true/);
  const ui=fs.readFileSync(new URL('../web/js/app.js',import.meta.url),'utf8');
  assert.doesNotMatch(ui,/\$\('pa-tier'\)\.hidden = ext;/);
  const info=fs.readFileSync(new URL('../packaging/macos/Info.plist',import.meta.url),'utf8');
  assert.match(info,/<key>LSUIElement<\/key>\s*<false\/>/);
});

test('copy/paste permissions are confined to the native app main frame', () => {
  const { allowedPermission } = require('../desktop/policy.cjs');
  const origin='http://127.0.0.1:47715';
  for(const name of ['clipboard-read','clipboard-sanitized-write']){
    assert.equal(allowedPermission(name,origin+'/',origin,true),true);
    assert.equal(allowedPermission(name,origin+'/',origin,false),false);
    assert.equal(allowedPermission(name,'https://example.com',origin,true),false);
  }
  for(const name of ['media','geolocation','openExternal','fileSystem','notifications'])assert.equal(allowedPermission(name,origin+'/',origin,true),false);
});

test('the locked setup offers only local Ollama models', () => {
  const html=fs.readFileSync(new URL('../web/index.html',import.meta.url),'utf8');
  const setup=html.slice(html.indexOf('id="ollama-setup"'),html.indexOf('id="view-setup"'));
  assert.match(setup,/id="ollama-models"/);
  assert.doesNotMatch(setup,/OpenRouter|LM Studio|data-setup-provider/);
});
