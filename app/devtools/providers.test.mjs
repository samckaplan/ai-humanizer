import test from 'node:test';
import assert from 'node:assert/strict';
import { PROVIDERS, chatRequest } from '../web/js/providers.js';

test('provider presets never download models', () => {
  assert.equal(PROVIDERS.openrouter.url, 'https://openrouter.ai/api/v1');
  assert.equal(PROVIDERS.openrouter.model, 'google/gemma-4-31b-it:free');
  assert.equal(PROVIDERS.lmstudio.url, 'http://127.0.0.1:1234/v1');
  assert.equal(PROVIDERS.ollama.url, 'http://127.0.0.1:11434/v1');
});

test('general models get source fidelity instruction; humanizer keeps native template', () => {
  const draft = 'Dr. Kim may measure 12 mg [[HZ_LOCK_0]].';
  for (const provider of ['openrouter','lmstudio','ollama']) {
    const r = chatRequest({provider,model:'general-model'},draft,{temperature:1,top_p:.95,top_k:0,min_p:0},512);
    assert.equal(r.messages[0].role,'system');
    assert.match(r.messages[0].content,/negation, uncertainty/);
    assert.equal(r.messages.at(-1).content,draft);
    assert.equal(r.model,'general-model');
    assert.equal(r.max_tokens,provider==='openrouter'?2048:512);
    assert.equal(r.stream,true);
    assert.equal(r.top_k,undefined);
  }
  const r=chatRequest({provider:'lmstudio',model:'humanizer-12b'},draft,{temperature:1,top_p:.95},512);
  assert.deepEqual(r.messages,[{role:'user',content:draft}]);
});

test('provider reasoning stays separate; blocked finish never completes', async () => {
  const { streamChat } = await import('../web/js/api.js');
  const original = globalThis.fetch;
  try {
    globalThis.fetch = async () => new Response('data: {"choices":[{"delta":{"reasoning":"private reasoning"}}]}\n\ndata: {"choices":[{"delta":{"content":"Rewrite"}}]}\n\ndata: {"choices":[{"delta":{},"finish_reason":"stop"}]}\n\n');
    const events=[];
    for await (const e of streamChat({})) events.push(e);
    assert.equal(events.filter(e=>e.content).map(e=>e.content).join(''),'Rewrite');
    assert.equal(events.at(-1).stop,true);
    globalThis.fetch = async () => new Response('data: {"choices":[{"delta":{},"finish_reason":"content_filter"}]}\n\n');
    await assert.rejects(async()=>{for await(const e of streamChat({})) assert.equal(e.stop,undefined)},/content_filter/);
  } finally { globalThis.fetch=original; }
});

test('empty provider completion fails visibly', async () => {
  const { streamChat } = await import('../web/js/api.js');
  const original=globalThis.fetch;
  globalThis.fetch=async()=>new Response('data: {"choices":[{"delta":{},"finish_reason":"length"}],"usage":{"completion_tokens":256}}\n\n');
  try { await assert.rejects(async()=>{for await(const e of streamChat({})) assert.equal(e.stop,undefined)},/no rewrite/i); }
  finally {globalThis.fetch=original}
});

test('truncated streams reject and release the response reader', async () => {
 const {streamChat}=await import('../web/js/api.js');
 const original=globalThis.fetch;
 let released=false;
 globalThis.fetch=async()=>({ok:true,body:{getReader(){let sent=false;return {
  async read(){if(sent)return {done:true};sent=true;return {value:new TextEncoder().encode('data: {"choices":[{"delta":{"content":"partial rewrite"}}]}\n\n'),done:false}},
  async cancel(){released=true}, releaseLock(){},
 }}}});
 try {await assert.rejects(async()=>{for await(const e of streamChat({})){}},/interrupted|incomplete/i);assert.equal(released,true)}
 finally{globalThis.fetch=original}
});
