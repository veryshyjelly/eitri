"""Exercise real HTTP intake and save-triggered judging in a disposable PTY."""
import html, re, shlex
import fcntl, json, os, pty, select, struct, subprocess, tempfile, termios, time, urllib.request
from pathlib import Path
repo = Path(__file__).resolve().parents[2]
fixtures = json.loads((repo/'website/dist/fixtures.json').read_text())
with tempfile.TemporaryDirectory(prefix='eitri-smoke-') as d:
    root=Path(d); f=next(x for x in fixtures if x['lang']=='python' and x['os']=='macos')
    (root/'solutions').mkdir(); (root/'base.py').write_text(''); (root/'eitri.yml').write_text(f['config'])
    binary=root/'eitri'
    subprocess.run(['go','build','-o',binary,'.'],cwd=repo,check=True)
    master,slave=pty.openpty(); fcntl.ioctl(slave,termios.TIOCSWINSZ,struct.pack('HHHH',35,110,0,0))
    child=subprocess.Popen([binary],cwd=root,stdin=slave,stdout=slave,stderr=slave,env={**os.environ,'TERM':'xterm-256color'})
    os.close(slave); captured=b''
    def drain():
        global captured
        while select.select([master],[],[],0)[0]:
            try:
                chunk=os.read(master,65536)
                if not chunk: break
                captured+=chunk
            except OSError: break
    try:
        # Wait for startup before sending the same shape as Competitive Companion.
        for _ in range(50):
            drain(); time.sleep(.1)
            try:
                data={'name':'A. Watermelon','url':f['problem']['url'],'memoryLimit':64,'timeLimit':1000,'tests':[{'input':'8\n','output':'YES\n'}]}
                req=urllib.request.Request('http://127.0.0.1:6174/',data=json.dumps(data).encode(),headers={'Content-Type':'application/json'})
                assert urllib.request.urlopen(req,timeout=1).status==200
                break
            except OSError:
                if child.poll() is not None: raise RuntimeError('Eitri exited before intake')
        else: raise RuntimeError('HTTP startup timed out')
        path=root/'solutions/4-A.py'
        # File creation precedes registration. Drain the PTY while waiting for
        # the watcher's acknowledgement so a full output buffer cannot stall Update.
        for _ in range(50):
            drain()
            if path.exists() and b'watching' in captured: break
            time.sleep(.1)
        else: raise RuntimeError('Source watch was not ready')
        path.write_text(f['code'])
        for _ in range(80):
            drain();time.sleep(.1)
            if b'AC' in captured: break
        assert b'AC' in captured,'Save-triggered AC was not displayed'
        print('PASS: real HTTP intake, filename routing, file generation, save watcher, compilation/run, and AC rendering (macOS/Python).')
        # Execute the actual POSIX curl snippet, without a shell. Never run
        # arbitrary commands extracted from a generated documentation page.
        reference=(repo/'website/dist/reference/index.html').read_text()
        command=html.unescape(re.search(r'id="http-tests".*?<code>(curl .*?)</code>',reference,re.S).group(1))
        args=shlex.split(command.replace(chr(92)+'\n',''))
        assert args[:-1]==['curl','-i','http://127.0.0.1:6174/tests','-H','Content-Type: application/json','--data']
        assert json.loads(args[-1])=={'input':'2\n','output':'NO\n'}
        response=subprocess.check_output(['curl','-q','-sS','--noproxy','*',*args[1:]],timeout=8)
        assert b'201 Created' in response and b'{"added":true}' in response,response
        os.write(master,b's')
        saved=root/'.eitri/4-A.py.json'
        for _ in range(50):
            drain()
            if b'Saved' in captured and saved.exists(): break
            time.sleep(.1)
        else: raise RuntimeError('Problem snapshot not saved')
        # Replay while the live UI still owns the Companion port.
        report=subprocess.check_output([binary,'--problem',saved,'--check','--json'],cwd=root,timeout=10)
        result=json.loads(report)
        assert result['status']=='AC' and len(result['cases'])==2,'Offline replay failed'
        os.write(master,b'q')
        assert child.wait(timeout=5)==0,'Failed to exit cleanly'
        print('PASS: reference curl command, keyboard export, independent offline replay and clean shutdown.')
        print('Not exercised: browser extension click, judge submission, desktop clipboard.')
    finally:
        child.terminate()
        try:child.wait(timeout=3)
        except subprocess.TimeoutExpired:child.kill();child.wait()
        os.close(master)
