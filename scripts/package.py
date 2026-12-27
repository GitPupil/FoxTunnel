"""Build standalone Windows and universal macOS archives with Go and Python."""
import hashlib, os, pathlib, plistlib, struct, subprocess, zipfile, json
P=pathlib.Path
out=P(os.getenv('FOXTUNNEL_DIST','dist'))
out.mkdir(parents=True,exist_ok=True)
def build(system, arch):
    target=out/('FoxTunnel.exe' if system=='windows' else 'mac-'+arch)
    flags='-s -w'+(' -H=windowsgui' if system=='windows' else '')
    subprocess.run(['go','build','-trimpath','-buildvcs=false','-ldflags',flags,'-o',str(target),'./cmd/foxtunnel'],check=True,
                   env=dict(os.environ,GOOS=system,GOARCH=arch,CGO_ENABLED='0'))
    return target.read_bytes()
def entry(z,path,b,mode=0o644):
    info=zipfile.ZipInfo(path)
    info.create_system=3
    info.external_attr=(0o100000|mode)<<16
    z.writestr(info,b,compress_type=zipfile.ZIP_DEFLATED)
def common(z):
    for name in ['README.md','README.en.md','LICENSE','PRIVACY.md','DISCLAIMER.md','SECURITY.md','CHANGELOG.md','CONTRIBUTING.md',
                 'ROADMAP.md','ci/ssh/README.md','ci/ui/README.md','ci/macos-integration/README.md',
                 'docs/images/foxtunnel.svg','docs/images/demo-zh.gif','docs/images/demo-en.gif',
                 'docs/images/settings.png','docs/images/settings-en.png',
                 'docs/images/servers.png','docs/images/servers-en.png',
                 'docs/images/wizard.png','docs/images/wizard-en.png',
                 'docs/images/monitor.png','docs/images/monitor-en.png']:
        entry(z,name,P(name).read_bytes())
    entry(z,'licenses/Go.txt',(P(subprocess.check_output(['go','env','GOROOT'],text=True).strip())/'LICENSE').read_bytes())
    for mod in ('github.com/energye/systray','github.com/ebitengine/purego'):
        d=P(json.loads(subprocess.check_output(['go','list','-m','-json',mod]))['Dir'])
        entry(z,'licenses/'+d.name+'.txt',(d/'LICENSE').read_bytes())
subprocess.run(['go','generate','./cmd/foxtunnel'],check=True)
win=build('windows','amd64')
pe=struct.unpack_from('<I',win,60)[0]
assert win[pe:pe+4]==b'PE\0\0' and struct.unpack_from('<H',win,pe+24+68)[0]==2
with zipfile.ZipFile(out/'FoxTunnel-Windows-x64.zip','w') as z:
    entry(z,'FoxTunnel.exe',win,0o755)
    common(z)
# Each architecture is page-aligned. Preserve Go's Mach-O segments and ad hoc signatures.
fat=bytearray(struct.pack('>II',0xcafebabe,2)+bytes(40))
for i,(arch,cpu) in enumerate([('amd64',0x01000007),('arm64',0x0100000c)]):
    data=build('darwin',arch)
    magic,c,sub,kind=struct.unpack_from('<IIII',data)
    assert (magic,c,kind)==(0xfeedfacf,cpu,2)
    fat.extend(bytes(-len(fat)%16384))
    struct.pack_into('>IIIII',fat,8+20*i,c,sub,len(fat),len(data),14)
    fat.extend(data)
    (out/('mac-'+arch)).unlink()
info=dict(CFBundleExecutable='FoxTunnel',CFBundleIdentifier='local.foxtunnel.desktop',
          CFBundleIconFile='FoxTunnel.icns',CFBundleName='FoxTunnel',CFBundleDisplayName='FoxTunnel',CFBundlePackageType='APPL',
          CFBundleShortVersionString='2.6.2',CFBundleVersion='2620',CFBundleInfoDictionaryVersion='6.0',
          LSUIElement=True,LSMinimumSystemVersion='13.0',NSHighResolutionCapable=True)
with zipfile.ZipFile(out/'FoxTunnel-macOS-Universal.zip','w') as z:
    entry(z,'FoxTunnel.app/Contents/Info.plist',plistlib.dumps(info))
    entry(z,'FoxTunnel.app/Contents/Resources/FoxTunnel.icns',P('ui/icons/FoxTunnel.icns').read_bytes())
    entry(z,'FoxTunnel.app/Contents/MacOS/FoxTunnel',fat,0o755)
    common(z)
with (out/'FoxTunnel-SHA256SUMS.txt').open('w',encoding='ascii',newline='\n') as f:
    for path in [out/'FoxTunnel-Windows-x64.zip',out/'FoxTunnel-macOS-Universal.zip']:
        with zipfile.ZipFile(path) as z:
            assert z.testzip() is None
            for name in ('PRIVACY.md','DISCLAIMER.md', 'LICENSE'):
                assert z.read(name) == P(name).read_bytes()
            print(path,z.namelist())
        print(hashlib.sha256(path.read_bytes()).hexdigest(),path.name,sep='  ',file=f)
