# Optional offscreen QA; requires an explicit Electron executable, never downloads one.
import http.server,threading,json,subprocess,tempfile,time,os,pathlib,base64,zipfile,io,collections
root=pathlib.Path(__file__).resolve().parents[2]
profile=pathlib.Path(tempfile.mkdtemp(prefix='humanizer-ui-'))
calls=collections.Counter()
class Mock(http.server.BaseHTTPRequestHandler):
 def log_message(self,*args):pass
 def do_GET(self):
  self.send_response(200);self.send_header('Content-Type','application/json');self.end_headers();self.wfile.write(b'{"data":[{"id":"existing-local-model"}]}')
 def do_POST(self):
  body=json.loads(self.rfile.read(int(self.headers['Content-Length'])))
  assert body['messages'][0]['role']=='system'
  draft=body['messages'][-1]['content']
  calls[draft]+=1
  if 'TEST_RATE_LIMIT' in draft:
   self.send_response(429);self.send_header('Content-Type','application/json');self.end_headers();self.wfile.write(b'{"error":{"message":"Mock rate limit reached"}}');return
  self.send_response(200);self.send_header('Content-Type','text/event-stream');self.end_headers()
  text=('On March 14, the team finished reviewing 42 files. The other 12 files may need a further review.' if draft.startswith('The team reviewed') else 'A clearer note: '+draft)
  if 'TEST_EMPTY' in draft:text=''
  if 'TEST_DISCONNECT' in draft:text='Partial TEST_DISCONNECT'
  if 'TEST_CANCEL' in draft:text='TEST_CANCEL '+('slow output '*100)
  try:
   for part in text.split(' ') if text else []:
    self.wfile.write(('data: '+json.dumps({'choices':[{'delta':{'content':part+' '}}]})+'\n\n').encode());self.wfile.flush()
    if 'TEST_CANCEL' in draft:time.sleep(.08)
   if 'TEST_DISCONNECT' not in draft:self.wfile.write(b'data: {"choices":[{"delta":{},"finish_reason":"stop"}]}\n\ndata: [DONE]\n\n')
  except (BrokenPipeError,ConnectionResetError):pass

server=http.server.ThreadingHTTPServer(('127.0.0.1',0),Mock)
threading.Thread(target=server.serve_forever,daemon=True).start()
(profile/'settings.json').write_text(json.dumps({'external':{'enabled':True,'provider':'lmstudio','url':f'http://127.0.0.1:{server.server_port}/v1','model':'existing-local-model'},'auto_update_check':False}))
exe=os.getenv('HUMANIZER_TEST_EXECUTABLE',str(root/'app/dist/dev/humanizer'))
log=(profile/'service.log').open('w')
p=subprocess.Popen([exe,'--no-browser','--serve','--data-dir',str(profile),'--port','47730','--idle-exit','0'],stdout=log,stderr=log)
try:
 time.sleep(1)
 doc=io.BytesIO()
 with zipfile.ZipFile(doc,'w') as z:z.writestr('word/document.xml','<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body><w:p><w:r><w:t>Imported 42 files — café 🧪.</w:t></w:r></w:p></w:body></w:document>')
 env={**os.environ,'HUMANIZER_UI_PROFILE':str(profile/'browser'),'HUMANIZER_UI_URL':'http://127.0.0.1:47730','HUMANIZER_UI_SHOTS':str(root/'app/.cache/ui-shots'),'HUMANIZER_UI_DOCX':base64.b64encode(doc.getvalue()).decode(),'HUMANIZER_UI_PDF':base64.b64encode((root/'app/internal/launcher/testdata/chrome_en.pdf').read_bytes()).decode()}
 electron=os.environ['HUMANIZER_ELECTRON_EXECUTABLE']
 r=subprocess.run([electron,str(root/'app/devtools/hidden-ui.cjs')],env=env,timeout=75)
 assert r.returncode==0,'Hidden UI failed'
 assert all(n==1 for draft,n in calls.items() if 'TEST_RATE_LIMIT' in draft or 'TEST_EMPTY' in draft or 'TEST_DISCONNECT' in draft),'Unexpected automatic provider retry'
 print('Mock requests:',sum(calls.values()),'automatic error retries: 0')
finally:
 p.terminate();p.wait(timeout=10);server.shutdown();log.close()
