import os, shutil, sys
import http.server, socket, threading, tempfile, pathlib, subprocess, json, time, struct
firefox = os.getenv("FIREFOX_BIN") or shutil.which("firefox") or (
    "/Applications/Firefox.app/Contents/MacOS/firefox" if sys.platform == "darwin"
    else r"C:\Program Files\Mozilla Firefox\firefox.exe"
)
log=[]
class Handler(http.server.BaseHTTPRequestHandler):
 def log_message(self,*a): pass
 def do_GET(self):
  global proxy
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
   if i in [1,3]:
    proxy=socket.socket();proxy.bind(('127.0.0.1',22181));proxy.listen()
    threading.Thread(target=socks,args=(proxy,),daemon=True).start()
   elif i in [2,4]:proxy.close()
  elif self.path.startswith('/path'):log.append(('direct',self.path))
  self.send_response(200);self.send_header('Content-Type','text/html');self.send_header('Access-Control-Allow-Origin','*');self.end_headers();self.wfile.write(body)
def socks(listener):
 try:
  while True:
   s,_=listener.accept()
   with s:
    s.settimeout(4)
    f=s.makefile('rb')
    f.read(f.read(2)[1]);s.sendall(b'\x05\x00')
    typ=f.read(4)[3]
    host=f.read(f.read(1)[0] if typ==3 else 4)
    f.read(2);s.sendall(bytes.fromhex('050000017f0000011234'))
    req=f.readline().split()
    if req and host==b"route.test":log.append(('proxy',req[1].decode(),host))
    s.sendall(b'HTTP/1.1 200 OK\r\nAccess-Control-Allow-Origin: *\r\nConnection: close\r\nContent-Length: 2\r\n\r\nok')
    f.close()
 except OSError:pass
server=http.server.ThreadingHTTPServer(('127.0.0.1',0),Handler)
threading.Thread(target=server.serve_forever,daemon=True).start()
with tempfile.TemporaryDirectory(ignore_cleanup_errors=True) as tmp:
 d=pathlib.Path(tmp)
 pac=d/'proxy.pac'
 pac.write_text(pathlib.Path("FoxTunnel.pac").read_text().replace(":1080",":22181"))
 prefs={'network.proxy.type':2,'network.proxy.autoconfig_url':pac.as_uri(),'network.proxy.failover_timeout':0,'network.proxy.socks_remote_dns':True,'network.dns.localDomains':'route.test','network.trr.mode':5,'browser.shell.checkDefaultBrowser':False}
 (d/'user.js').write_text(''.join('user_pref("'+k+'", '+json.dumps(v)+');\n' for k,v in prefs.items()))
 subprocess.run([firefox,'-headless','-no-remote','-profile',tmp,'--screenshot',str(d/'result.png'),'http://127.0.0.1:%s/'%server.server_port],timeout=60,check=True)
 print(log)
 assert [a[0] for a in log]==['direct','proxy','direct','proxy','direct']
