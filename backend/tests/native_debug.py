"""Exercise a local codelldb with a Host Core prepared program."""
import json
import os
from pathlib import Path
import signal
import subprocess as sp


def debug_launch(adapter, ws, prepared):
    with sp.Popen([adapter], cwd=ws, stdin=sp.PIPE, stdout=sp.PIPE, start_new_session=True) as p:
        seq = 0
        events = []

        def send(command, **arguments):
            nonlocal seq
            seq += 1
            body = json.dumps(dict(seq=seq, type='request', command=command, arguments=arguments)).encode()
            p.stdin.write('Content-Length: {}\r\n\r\n'.format(len(body)).encode()+body)
            p.stdin.flush()

        def wait(name):
            while name not in events:
                header = p.stdout.readline()
                assert header.startswith(b'Content-Length:'), (name, header)
                size = int(header.split(b':')[1])
                assert 0 < size < 8 << 20 and p.stdout.readline() == b'\r\n'
                msg = json.loads(p.stdout.read(size))
                if msg['type'] == 'response':
                    assert msg['success'], msg.get('message')
                    events.append(msg['command'])
                else:
                    events.append(msg.get('event'))
                    if msg.get('event') == 'exited':
                        assert msg['body']['exitCode'] == 0

        try:
            send('initialize', adapterID='lldb', linesStartAt1=True, columnsStartAt1=True, pathFormat='path')
            wait('initialize')
            send('launch', program=str(ws / prepared['program']), cwd=str(ws / prepared['workingDirectory']),
                 args=prepared['arguments'], stopOnEntry=True, terminal='console')
            wait('initialized')
            send('configurationDone')
            wait('stopped')
            send('continue', threadId=0)
            wait('exited')
            send('disconnect', terminateDebuggee=True)
            wait('disconnect')
            print('CodeLLDB: entry stop, continue and exit OK', flush=True)
        finally:
            if p.poll() is None:
                os.killpg(p.pid, signal.SIGKILL)
