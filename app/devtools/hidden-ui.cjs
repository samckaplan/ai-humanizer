// Isolated renderer workflow harness; native shell acceptance uses native-ui.mjs.
const { app, BrowserWindow } = require('electron');
const fs = require('node:fs');
const assert = require('node:assert/strict');
app.setPath('userData', process.env.HUMANIZER_UI_PROFILE);
app.setActivationPolicy('prohibited');
app.commandLine.appendSwitch('disable-gpu');
const wait = ms => new Promise(r => setTimeout(r,ms));
app.whenReady().then(async()=>{
 const win=new BrowserWindow({show:false,width:980,height:700,webPreferences:{offscreen:true,nodeIntegration:false,contextIsolation:true,backgroundThrottling:false}});
 const errors=[];
 const flows=[];
 win.webContents.on('console-message',event=>{if(event.level==='error'||event.level===3)errors.push(event.message)});
 const run=code=>win.webContents.executeJavaScript(code,true);
 const until=async code=>{for(let i=0;i<160;i++){if(await run(code))return;await wait(100)}throw Error('UI timeout: '+code)};
 await win.loadURL(process.env.HUMANIZER_UI_URL+'/?lang=en&theme=light');
 await until("!document.getElementById('view-editor').hidden");
 const initial=await run("document.getElementById('draft').value");
 assert.equal(initial,'');
 await run("document.getElementById('draft').value='The team reviewed 42 files on March 14. Another review may be needed for 12 files.'; document.getElementById('draft').dispatchEvent(new Event('input',{bubbles:true}));document.getElementById('btn-go').click()");
 await until("!document.getElementById('btn-go').classList.contains('running') && document.getElementById('output').textContent.length>20");
 const output=await run("document.getElementById('output').textContent");
 for(const n of ['42','14','12'])assert.ok(output.includes(n));
 assert.ok(output.includes('may'));
 assert.ok(!(await run("document.getElementById('brand-tag').textContent")).includes('12B'));
 fs.mkdirSync(process.env.HUMANIZER_UI_SHOTS,{recursive:true});
 for(const [width,height] of [[980,700],[1360,840]]){
  win.setContentSize(width,height); await wait(200);
  fs.writeFileSync(`${process.env.HUMANIZER_UI_SHOTS}/editor-${width}x${height}.png`,(await win.webContents.capturePage()).toPNG());
 }
 await run("document.getElementById('pa-external').click()");
 await until("!document.getElementById('ext').hidden && !document.getElementById('ext-provider').disabled");
 for(const [provider,url] of [['openrouter','https://openrouter.ai/api/v1'],['lmstudio','http://127.0.0.1:1234/v1'],['ollama','http://127.0.0.1:11434/v1']]){
  const actual=await run(`(()=>{let s=document.getElementById('ext-provider');s.value=${JSON.stringify(provider)};s.dispatchEvent(new Event('change'));return {url:document.getElementById('ext-url').value,key:document.getElementById('ext-key').value,enabled:document.getElementById('ext-enabled').checked}})()`);
  assert.equal(actual.url,url);assert.equal(actual.key,'');assert.equal(actual.enabled,true);
 }
 for(const [width,height] of [[980,700],[1360,840]]){
  win.setContentSize(width,height);await wait(200);
  const metrics=await run("(()=>{let d=document.getElementById('ext'),b=document.getElementById('ext-save').getBoundingClientRect();return {overflow:document.documentElement.scrollWidth>innerWidth,saveVisible:b.bottom<=innerHeight&&b.top>=0,provider:!!document.getElementById('ext-provider')}})()");
  assert.equal(metrics.overflow,false);assert.equal(metrics.saveVisible,true);assert.equal(metrics.provider,true);
  fs.writeFileSync(`${process.env.HUMANIZER_UI_SHOTS}/providers-${width}x${height}.png`,(await win.webContents.capturePage()).toPNG());
 }
 // All fixtures below are synthetic; clipboard is stubbed so the owner's clipboard stays intact.
 await run("document.getElementById('ext-close').click();window.confirm=()=>true;Object.defineProperty(navigator,'clipboard',{configurable:true,value:{readText:async()=> 'Paste workflow 42',writeText:async text=>{window.__copied=text}}})");
 const originalExternal=await run("fetch('/app/external').then(r=>r.json())");
 const historySize=()=>run("JSON.parse(localStorage.getItem('hz.history.v1')||'[]').length");
 const setDraft=text=>run(`(()=>{let d=document.getElementById('draft');d.value=${JSON.stringify(text)};d.dispatchEvent(new Event('input',{bubbles:true}))})()`);
 const click=id=>run(`document.getElementById(${JSON.stringify(id)}).click()`);
 const rewrite=async text=>{await setDraft(text);await click('btn-go');await wait(120);await until("!document.getElementById('btn-go').classList.contains('running')");};
 await click('btn-diff');assert.equal(await run("document.getElementById('btn-diff').getAttribute('aria-pressed')"),'false');
 assert.equal(await run("document.getElementById('output').textContent"),output);flows.push('diff toggle');
 await click('btn-copy');await until("window.__copied!==undefined");assert.equal(await run('window.__copied'),output.trim());flows.push('copy contract');
 const exportPath=process.env.HUMANIZER_UI_PROFILE+'/export.txt';
 const download=new Promise((resolve,reject)=>{win.webContents.session.once('will-download',(_event,item)=>{item.setSavePath(exportPath);item.once('done',(_e,state)=>state==='completed'?resolve():reject(Error('download '+state)))})});
 await click('btn-download-text');await download;assert.equal(fs.readFileSync(exportPath,'utf8'),output.trim());flows.push('text export');
 await click('btn-theme');assert.equal(await run("document.documentElement.getAttribute('data-theme')"),'dark');flows.push('theme');
 await run("document.querySelector('button[data-lang=zh]').click()");assert.equal(await run("document.documentElement.getAttribute('data-lang')"),'zh');
 await run("document.querySelector('button[data-lang=en]').click()");flows.push('language');
 await click('btn-clear');await click('btn-paste');await until("document.getElementById('draft').value==='Paste workflow 42'");flows.push('paste contract');
 await setDraft('Dr. Quill may review 42 files.');
 await run("(()=>{let d=document.getElementById('draft');d.focus();d.setSelectionRange(0,9);d.dispatchEvent(new Event('select'));document.getElementById('btn-create-fact').click()})()");
 assert.ok((await run("document.getElementById('facts-list').textContent")).includes('Dr. Quill'));
 await click('btn-go');await wait(120);await until("!document.getElementById('btn-go').classList.contains('running')");
 assert.ok((await run("document.getElementById('output').textContent")).includes('Dr. Quill'));flows.push('protected fact rewrite');
 for(const [kind,base64,match] of [['docx',process.env.HUMANIZER_UI_DOCX,'Imported 42 files'],['pdf',process.env.HUMANIZER_UI_PDF,'Quarterly note']]){
  await run(`(()=>{const bytes=Uint8Array.from(atob(${JSON.stringify(base64)}),c=>c.charCodeAt(0));let dt=new DataTransfer();dt.items.add(new File([bytes],'public-fixture.${kind}'));let i=document.getElementById('document-file');i.files=dt.files;i.dispatchEvent(new Event('change',{bubbles:true}))})()`);
  await until(`document.getElementById('draft').value.includes(${JSON.stringify(match)})`);
  if(kind==='docx')assert.ok((await run("document.getElementById('draft').value")).includes('🧪'));
  flows.push(kind+' import');
 }
 await rewrite('History restoration 42 files may need review.');
 const history=await historySize();assert.ok(history>=2);
 await setDraft('temporary draft');await click('btn-history');
 await run("document.querySelector('#hist .hist-text').click()");await until("document.getElementById('draft').value.startsWith('History restoration')");flows.push('history restore');
 if(await run("document.getElementById('drawer').classList.contains('open')"))await click('btn-drawer-close');
 for(const [marker,error] of [['TEST_RATE_LIMIT','rate limit'],['TEST_EMPTY','no rewrite'],['TEST_DISCONNECT','interrupted']]){
  const before=await historySize();await rewrite(marker+' sample text');
  await until("!document.getElementById('out-notice').hidden");
  assert.ok((await run("document.getElementById('out-notice').textContent")).toLowerCase().includes(error));
  assert.equal(await historySize(),before);flows.push(marker);
 }
 const beforeCancel=await historySize();await setDraft('TEST_CANCEL sample text');await click('btn-go');
 await until("document.getElementById('btn-go').classList.contains('running') && document.getElementById('output').textContent.length>3");await click('btn-go');await until("!document.getElementById('btn-go').classList.contains('running')");assert.equal(await historySize(),beforeCancel);flows.push('cancel');
 for(const provider of ['ollama','lmstudio']){
  await click('pa-external');await until("!document.getElementById('ext').hidden && !document.getElementById('ext-provider').disabled");
  await run(`(()=>{let s=document.getElementById('ext-provider');s.value=${JSON.stringify(provider)};s.dispatchEvent(new Event('change'));document.getElementById('ext-url').value=${JSON.stringify(originalExternal.url)};document.getElementById('ext-model').value='existing-local-model'})()`);
  await click('ext-save');await until("document.getElementById('ext').hidden");
  assert.equal((await run("fetch('/app/external').then(r=>r.json())")).provider,provider);
  await rewrite(provider+' saved settings 42 files.');
  assert.ok((await run("document.getElementById('output').textContent")).includes(provider));flows.push(provider+' settings + rewrite');
 }
 await setDraft('Persistent draft 42 files.');await wait(500);const savedHistory=await historySize();
 await win.loadURL(process.env.HUMANIZER_UI_URL+'/');await until("!document.getElementById('view-editor').hidden");
 assert.equal(await run("document.getElementById('draft').value"),'Persistent draft 42 files.');assert.equal(await historySize(),savedHistory);assert.equal(await run("document.documentElement.getAttribute('data-theme')"),'dark');flows.push('reload persistence');
 // HTTP failures are intentionally exercised above; only JS exceptions count as unexpected console errors.
 assert.deepEqual(errors.filter(e=>!e.startsWith('Failed to load resource:')),[]);
 console.log(JSON.stringify({ok:true,streaming:true,presets:3,viewports:2,workflows:flows,unexpectedConsoleErrors:0}));
 win.destroy();app.quit();
}).catch(e=>{console.error(e.stack);app.exit(1)});
