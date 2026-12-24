"""Build standalone Windows and universal macOS archives with Go and Python."""
import hashlib, os, pathlib, plistlib, struct, subprocess, zipfile, json
P=pathlib.Path
out=P('dist')
out.mkdir(exist_ok=True)
def build(system, arch):
    target=out/('AliyunTray.exe' if system=='windows' else 'mac-'+arch)
    flags='-s -w'+(' -H=windowsgui' if system=='windows' else '')
    subprocess.run(['go','build','-trimpath','-ldflags',flags,'-o',str(target),'.'],check=True,
                   env=dict(os.environ,GOOS=system,GOARCH=arch,CGO_ENABLED='0'))
    return target.read_bytes()
def entry(z,path,b,mode=0o644):
    info=zipfile.ZipInfo(path)
    info.create_system=3
    info.external_attr=(0o100000|mode)<<16
    z.writestr(info,b,compress_type=zipfile.ZIP_DEFLATED)
def common(z):
    entry(z,'使用说明.txt',b'\xef\xbb\xbf'+P('README.md').read_bytes())
    entry(z,'licenses/Go.txt',(P(subprocess.check_output(['go','env','GOROOT'],text=True).strip())/'LICENSE').read_bytes())
    for mod in ('github.com/energye/systray','github.com/ebitengine/purego'):
        d=P(json.loads(subprocess.check_output(['go','list','-m','-json',mod]))['Dir'])
        entry(z,'licenses/'+d.name+'.txt',(d/'LICENSE').read_bytes())
win=build('windows','amd64')
pe=struct.unpack_from('<I',win,60)[0]
assert win[pe:pe+4]==b'PE\0\0' and struct.unpack_from('<H',win,pe+24+68)[0]==2
with zipfile.ZipFile(out/'AliyunTray-Windows-x64.zip','w') as z:
    entry(z,'AliyunTray.exe',win,0o755)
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
info=dict(CFBundleExecutable='AliyunTray',CFBundleIdentifier='local.aliyuntray.desktop',
          CFBundleName='AliyunTray',CFBundleDisplayName='阿里云代理',CFBundlePackageType='APPL',
          CFBundleShortVersionString='2.0.0',CFBundleVersion='2',CFBundleInfoDictionaryVersion='6.0',
          LSUIElement=True,LSMinimumSystemVersion='13.0',NSHighResolutionCapable=True)
with zipfile.ZipFile(out/'AliyunTray-macOS-Universal.zip','w') as z:
    entry(z,'AliyunTray.app/Contents/Info.plist',plistlib.dumps(info))
    entry(z,'AliyunTray.app/Contents/MacOS/AliyunTray',fat,0o755)
    common(z)
with (out/'SHA256SUMS.txt').open('w') as f:
    for path in sorted(out.glob('AliyunTray-*.zip')):
        with zipfile.ZipFile(path) as z:
            assert z.testzip() is None
            print(path,z.namelist())
        print(hashlib.sha256(path.read_bytes()).hexdigest(),path.name,file=f)
