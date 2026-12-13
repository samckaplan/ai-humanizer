// Exercise the packaged BrowserWindow through CDP using only synthetic Ollama responses.
import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import http from 'node:http';
import net from 'node:net';
import { spawn } from 'node:child_process';
import { once } from 'node:events';
import { fileURLToPath } from 'node:url';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const profile = fs.mkdtempSync(path.join(os.tmpdir(), 'humanizer-native-'));
const wait = ms => new Promise(resolve => setTimeout(resolve, ms));
const address = async server => {
  server.listen(0, '127.0.0.1');
  await once(server, 'listening');
  return server.address().port;
};
const debugSocket = net.createServer();
const debug = await address(debugSocket);
await new Promise(resolve => debugSocket.close(resolve));
const model = 'hf.co/akhaliq/open-humanizer-4b:Q4_K_M';
const calls = [];
let endEarly = false;
const mock = http.createServer(async (req, res) => {
  const send = data => res.end(JSON.stringify(data));
  switch (req.url) {
    case '/api/status': send({cloud: {disabled: true}}); break;
    case '/api/tags': send({models: [{name: model, size: 2_050_000_000}, {name: 'generic', size: 9}]}); break;
    case '/api/show': send({model_info: {'general.architecture': 'qwen3', 'qwen3.context_length': 65536,
      'qwen3.block_count': 16, 'qwen3.attention.head_count_kv': 4,
      'qwen3.attention.key_length': 128, 'qwen3.attention.value_length': 128}}); break;
    case '/api/chat': {
      let body = '';
      for await (const part of req) body += part;
      const value = JSON.parse(body);
      calls.push(value);
      res.setHeader('Content-Type', 'application/x-ndjson');
      const content = calls.length === 1 || endEarly ? 'Too short.' :
        value.messages.at(-1).content.replaceAll('provided', 'supplied');
      res.write(JSON.stringify({message: {content, thinking:'not visible'}, done:false}) + '\n');
      res.end(endEarly ? '' : JSON.stringify({done:true, done_reason:'stop', eval_count:100, eval_duration:1000000000}) + '\n');
      break;
    }
    default: res.writeHead(404).end();
  }
});
const ollamaPort = await address(mock);
const executable = process.env.HUMANIZER_NATIVE_EXECUTABLE;
assert.ok(executable, 'Set HUMANIZER_NATIVE_EXECUTABLE to the packaged app executable');
const log = fs.openSync(path.join(profile, 'desktop.log'), 'w');
const child = spawn(executable, [`--remote-debugging-port=${debug}`, '--remote-debugging-address=127.0.0.1'], {
  env: {...process.env, HUMANIZER_HEADLESS:'1', HUMANIZER_DESKTOP_DATA_DIR:profile, HUMANIZER_OLLAMA_PORT:String(ollamaPort)},
  stdio:['ignore', log, log],
});
let socket;
try {
  let target;
  for (let i = 0; i < 150 && !target; i++) {
    if (child.exitCode !== null) throw Error(fs.readFileSync(path.join(profile, 'desktop.log'), 'utf8'));
    try {
      const res = await fetch(`http://127.0.0.1:${debug}/json/list`);
      target = (await res.json()).find(t => t.type === 'page' && t.url.startsWith('http://127.0.0.1:'));
    } catch { /* Wait for the sandboxed window. */ }
    if (!target) await wait(100);
  }
  assert.ok(target, 'Production window did not open');
  socket = new WebSocket(target.webSocketDebuggerUrl);
  await new Promise((resolve, reject) => { socket.onopen = resolve; socket.onerror = reject; });
  const pending = new Map();
  let next = 0;
  socket.onmessage = e => {
    const {id, result, error} = JSON.parse(e.data);
    const p = pending.get(id);
    if (!p) return;
    pending.delete(id);
    clearTimeout(p.timer);
    if (error) p.reject(new Error(error.message)); else p.resolve(result);
  };
  const cdp = (method, params={}) => new Promise((resolve, reject) => {
    const id = ++next;
    const timer = setTimeout(() => { pending.delete(id); reject(Error('CDP timeout: '+method)); }, 12000);
    pending.set(id, {resolve, reject, timer});
    socket.send(JSON.stringify({id, method, params}));
  });
  const run = async expression => {
    const r = await cdp('Runtime.evaluate', {expression, awaitPromise:true, returnByValue:true, userGesture:true});
    if (r.exceptionDetails) throw new Error(JSON.stringify(r.exceptionDetails));
    return r.result.value;
  };
  const until = async expression => {
    for (let i = 0; i < 150; i++) {
      if (await run(expression)) return;
      await wait(100);
    }
    throw new Error('UI timeout: ' + expression);
  };
  await until("document.querySelector('#ollama-setup')?.hidden === false && document.querySelectorAll('.ollama-row').length===3");
  await run("document.querySelector('[data-lang=en]').click()");
  assert.equal(await run("typeof require"), "undefined");
  assert.equal(await run("document.querySelector('#view-setup').hidden"), true);
  assert.equal(await run("fetch('/app/external').then(r=>r.status)"), 404);
  const shots = process.env.HUMANIZER_QA_SCREENSHOTS || path.join(root, '.cache/native-ui');
  fs.mkdirSync(shots, {recursive:true});
  for (const [width,height] of [[980,700],[1360,840]]) {
    await cdp('Emulation.setDeviceMetricsOverride', {width,height,deviceScaleFactor:1,mobile:false});
    await wait(120);
    assert.equal(await run("document.documentElement.scrollWidth > innerWidth"), false);
    assert.ok(await run("document.querySelector('#ollama-refresh').getBoundingClientRect().bottom <= innerHeight"));
    fs.writeFileSync(path.join(shots,`setup-${width}x${height}.png`), Buffer.from((await cdp('Page.captureScreenshot')).data,'base64'));
  }
  await run("document.querySelector('.ollama-row button').click()");
  await until("!document.querySelector('#view-editor').hidden");
  const draft = 'The team provided 42 test reports. The lab will review the next batch in January.\n\n'.repeat(95).trim();
  await run(`document.querySelector('#draft').value=${JSON.stringify(draft)}; document.querySelector('#draft').dispatchEvent(new Event('input'))`);
  await until("!document.querySelector('#btn-go').disabled");
  await run("document.querySelector('#btn-go').click()");
  await until("document.querySelector('#output').textContent.includes('supplied') && !document.querySelector('#btn-go').classList.contains('running')");
  assert.equal(calls.length,2,'Recover from one early EOS without sending separate paragraphs');
  for (const call of calls) {
    assert.equal(call.messages.at(-1).content,draft);
    assert.ok(call.options.num_ctx > 4096);
    assert.equal(call.truncate,false);
    assert.equal(call.shift,false);
  }
  assert.equal(await run("document.querySelector('#output').textContent.includes('not visible')"), false);
  fs.writeFileSync(path.join(shots,'editor.png'), Buffer.from((await cdp('Page.captureScreenshot')).data,'base64'));
  endEarly = true;
  await run("document.querySelector('#btn-go').click()");
  await until("!document.querySelector('#out-notice').hidden && !document.querySelector('#btn-go').classList.contains('running')");
  assert.ok(await run("document.querySelector('#btn-copy').disabled"));
  console.log('Native mock QA passed: local-only picker, adaptive whole-draft request, premature EOS recovery, rejected interrupted stream.');
} finally {
  socket?.close();
  if (child.exitCode === null && child.signalCode === null) {
    child.kill('SIGTERM');
    await Promise.race([once(child, 'exit').catch(() => {}), wait(5000)]);
  }
  mock.close();
  fs.closeSync(log);
}
