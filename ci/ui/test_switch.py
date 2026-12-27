import os, shutil, sys, re, base64
import http.server, socket, threading, tempfile, pathlib, subprocess, json, time, struct
firefox = os.getenv("FIREFOX_BIN") or shutil.which("firefox") or (
    "/Applications/Firefox.app/Contents/MacOS/firefox" if sys.platform == "darwin"
    else r"C:\Program Files\Mozilla Firefox\firefox.exe"
)
log=[]
def bind_proxy(port):
 listener=socket.socket()
 if os.name!='nt':
  listener.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,1)
 listener.bind(('127.0.0.1',port))
 listener.settimeout(.1)
 return listener
proxy=bind_proxy(0)
port=proxy.getsockname()[1]
class Handler(http.server.BaseHTTPRequestHandler):
 def log_message(self,*a): pass
 def do_GET(self):
  global proxy,stop,worker
  body=b'ok'
  if self.path=='/':
   body=b"""<script>
for(let i=0;i<5;i++){
 let r=new XMLHttpRequest();r.open("GET","/toggle"+i,false);r.send();
 try{r.open("GET","http://route.test:"+location.port+"/path"+i,false);r.send()}catch(e){}
}
</script>"""
  elif self.path.startswith('/toggle'):
   i=int(self.path[-1])
   toggles.append(i)
   if i in [1,3]:
    if i==3:proxy=bind_proxy(port)
    proxy.listen()
    stop=threading.Event()
    worker=threading.Thread(target=socks,args=(proxy,stop),daemon=True)
    worker.start()
   elif i in [2,4]:
    # Closing a socket from another thread may leave accept blocked on macOS.
    stop.set()
    worker.join(5)
    proxy.close()
    if worker.is_alive():raise TimeoutError('SOCKS worker did not stop')
  elif self.path.startswith('/path'):log.append(('direct',self.path))
  self.send_response(200);self.send_header('Content-Type','text/html');self.send_header('Access-Control-Allow-Origin','*');self.end_headers();self.wfile.write(body)
def socks(listener,stop):
 while not stop.is_set():
  try:s,_=listener.accept()
  except socket.timeout:continue
  try:
   with s,s.makefile('rb') as f:
    s.settimeout(4)
    f.read(f.read(2)[1]);s.sendall(b'\x05\x00')
    typ=f.read(4)[3]
    host=f.read(f.read(1)[0] if typ==3 else 4)
    f.read(2);s.sendall(bytes.fromhex('050000017f0000011234'))
    req=f.readline().split()
    if req and host==b"route.test":log.append(('proxy',req[1].decode(),host))
    s.sendall(b'HTTP/1.1 200 OK\r\nAccess-Control-Allow-Origin: *\r\nConnection: close\r\nContent-Length: 2\r\n\r\nok')
  except (OSError,IndexError):continue
server=http.server.ThreadingHTTPServer(('127.0.0.1',0),Handler)
threading.Thread(target=server.serve_forever,daemon=True).start()
def run(strict=None):
 global proxy, port, toggles
 toggles=[]
 log.clear()
 if strict:
  proxy=bind_proxy(0)
  port=proxy.getsockname()[1]
 with tempfile.TemporaryDirectory(ignore_cleanup_errors=True) as tmp:
  d=pathlib.Path(tmp)
  pac=d/'proxy.pac'
  pac.write_text((pathlib.Path(__file__).resolve().parents[2] / "ui/FoxTunnel.pac").read_text().replace(":1080",f":{port}"))
  prefs={'network.proxy.type':2,'network.proxy.autoconfig_url':pac.as_uri(),'network.proxy.failover_timeout':0,'network.proxy.socks_remote_dns':True,'network.dns.localDomains':'route.test','network.trr.mode':5,'browser.shell.checkDefaultBrowser':False}
  prefix=''
  if strict:
   prefix=pathlib.Path(strict).read_text(encoding='utf8')
   encoded=re.search(r'base64,([a-zA-Z0-9+/=]+)',prefix)[1]
   script,n=re.subn(rb'127[.]0[.]0[.]1:[0-9]+', f'127.0.0.1:{port}'.encode(),base64.b64decode(encoded))
   assert n==1
   prefix=prefix.replace(encoded,base64.b64encode(script).decode())
   prefs={k:v for k,v in prefs.items() if not k.startswith('network.proxy.')}
  (d/'user.js').write_text(prefix+''.join('user_pref("'+k+'", '+json.dumps(v)+');\n' for k,v in prefs.items()),encoding='utf8')
  subprocess.run([firefox,'-headless','-no-remote','-profile',tmp,'--screenshot',str(d/'result.png'),'http://127.0.0.1:%s/'%server.server_port],timeout=60,check=True)
  print(log)
  assert toggles==list(range(5))
  assert [a[:2] for a in log]==[('proxy' if i%2 else 'direct',f'/path{i}') for i in range(5) if not strict or i%2]
run()
if os.getenv('STRICT_TEST_JS'):
 run(os.environ['STRICT_TEST_JS'])
