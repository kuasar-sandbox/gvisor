# Copyright 2026 The Kuasar Sandbox Authors.
# SPDX-License-Identifier: Apache-2.0

import array
import fcntl
import json
import os
from pathlib import Path
import socket
import struct
import subprocess as sp
import sys
import threading
import time

from holdmap import parse

if not __debug__:
    raise RuntimeError('run without -O')
base = Path.cwd()
for directory in ('empty', 'state', 'image'):
    (base / directory).mkdir()
cfg = {
    'ociVersion': '1.0.2',
    'root': {'path': str(base / 'empty'), 'readonly': True},
    'annotations': {
        'dev.kuasar.sandbox.root': 'v1',
        'dev.gvisor.spec.rootfs.type': 'erofs',
        'dev.gvisor.spec.rootfs.source': str(base / 'bundle.raw'),
    },
    'process': {
        'args': ['/test-init', 'wait'], 'cwd': '/',
        'capabilities': {k: ['CAP_SYS_ADMIN', 'CAP_DAC_OVERRIDE']
                         for k in ['effective', 'bounding', 'permitted']},
        'user': {'uid': 0, 'gid': 0},
        'env': ['PATH=/sysroot/bin'],
    },
    'linux': {
        'resources': {'memory': {'limit': 512 * 1024 ** 2}},
        'namespaces': [{'type': n} for n in ('mount', 'pid', 'uts', 'ipc', 'network')],
    },
}
Path('config.json').write_text(json.dumps(cfg))
opts = [
    str(Path(sys.argv[1]).resolve()), '--root=' + str(base / 'state'),
    '--platform=systrap', '--network=none', '--allow-connected-on-save=false',
    '--allow-live-tcp-migration=false', '--ignore-cgroups', '--overlay2=none',
    '--directfs=false', '--debug', '--debug-log=' + str(base / 'log'),
]
alias = 'ks-initial'


def run(*args, fds=(), check=True):
    # Detached runsc starts a long-lived task inheriting its stdout/stderr.
    capture = not (args[0] == 'run' and check)
    done = sp.run(opts + list(args), capture_output=capture, timeout=20, pass_fds=fds)
    if check and done.returncode:
        print('FAILED', args, done.returncode, (done.stderr or b'')[-400:])
        done.check_returncode()
    return done


def rpc(method, args, files=(), error=None):
    with socket.socket(socket.AF_UNIX, socket.SOCK_STREAM) as conn:
        conn.settimeout(12)
        conn.connect(str(base / 'state' / ('runsc-' + alias + '.sock')))
        body = json.dumps({'method': method, 'arg': args}).encode()
        rights = [(socket.SOL_SOCKET, socket.SCM_RIGHTS, array.array('i', files))] if files else []
        assert conn.sendmsg([body], rights) == len(body)
        raw, anc, flags, _ = conn.recvmsg(65536, socket.CMSG_SPACE(128))
        assert not flags & socket.MSG_CTRUNC
        while True:
            try:
                reply = json.loads(raw)
                break
            except json.JSONDecodeError:
                chunk = conn.recv(65536)
                assert chunk and len(raw) < 1024 * 1024
                raw += chunk
        fds = []
        for level, typ, data in anc:
            if level == socket.SOL_SOCKET and typ == socket.SCM_RIGHTS:
                items = array.array('i')
                items.frombytes(data)
                fds.extend(items)
        print(method, str(reply)[:320])
        if error:
            assert not reply['success'] and error in reply['err'] and (not fds)
        else:
            assert reply['success'], str(reply)[:320]
        return (reply['result'], fds)


def capture():
    run('pause', alias)
    _, (usage, live) = rpc('Usage.UsageFD', {'Version': 1})
    targets = [os.memfd_create(name) for name in ('execution', 'metadata', 'pages')]
    try:
        req = {'Epoch': 2, 'metadata': {'compression': 'none'}, 'have_pages_file': True,
               'Resume': True, 'app_mf_exclude_committed_zero_pages': False}
        assert rpc('containerManager.KuasarPrepare', req, targets)[0] == 'prepared'
        assert rpc('containerManager.KuasarDecide', {'Epoch': 2, 'Action': 'retire'})[0] == 'retiring'
        run('delete', '--force', alias)
        state, meta, payload = [os.pread(fd, os.fstat(fd).st_size, 0) for fd in targets]
        assert state and meta and (not payload)
        print('capture state, metadata, pages stream', len(state), len(meta), len(payload))
        prior = b''
        if Path('image/pages.img').exists():
            prior = Path('image/pages.img').read_bytes()
            Path('image').rename('previous')
            Path('image').mkdir()
        Path('image/checkpoint.img').write_bytes(state)
        Path('image/pages_meta.img').write_bytes(meta)
        ranges, vvar = parse(meta)
        with open('image/pages.img', 'xb') as out:
            for stream, size, off, parent in ranges:
                assert stream == out.tell() and parent >= -2
                data = os.pread(live, size, off) if parent == -1 else vvar if parent == -2 else prior[parent:parent + size]
                assert len(data) == size
                out.write(data)
            print('materialized retained pages including VVAR', out.tell())
    finally:
        for fd in [usage, live] + targets:
            os.close(fd)


TUNSETIFF = 0x400454ca
IFF_TAP = 0x0002
IFF_NO_PI = 0x1000
IFF_VNET_HDR = 0x4000


def tap(idx, extra=0):
    name = 'tap' + str(idx)
    fd = os.open('/dev/net/tun', os.O_RDWR | os.O_NONBLOCK)
    fcntl.ioctl(fd, TUNSETIFF, struct.pack('16sH22x', name.encode(), IFF_TAP | IFF_NO_PI | extra))
    print('network attach', name)
    if extra:
        return fd
    for cmd in ['ip link set ' + name + ' up', 'ip addr add 192.0.2.1/24 dev ' + name]:
        sp.run(cmd.split(), check=True)
    return fd


def released(idx):
    name = 'tap' + str(idx)
    for _ in range(50):
        try:
            socket.if_nametoindex(name)
        except OSError:
            return
        time.sleep(0.05)
    raise AssertionError(f'{name} queue still live')


def peer():
    while True:
        c, addr = sock.accept()
        clients.append((c, addr))
        threading.Thread(target=reply, args=(c,), daemon=True).start()


def reply(c):
    try:
        while True:
            d = c.recv(128)
            if not d:
                break
            c.sendall(d)
    except OSError:
        pass


def check(idx, kind, n):
    for i in range(25):
        try:
            s = socket.create_connection(('192.0.2.2', 8899), timeout=1)
            break
        except ConnectionRefusedError:
            time.sleep(0.04)
    else:
        raise AssertionError('no listener')
    s.settimeout(8)
    with s.makefile() as f:
        d = f.readline(2048).split()
    print('state', idx, d, 'accepted', len(clients))
    assert d[0:2] == [str(idx), kind] and len(clients) == n
    s.close()
    return d[2]


def abort():
    run('pause', alias)
    targets = [os.memfd_create(name) for name in ('execution', 'metadata', 'pages')]
    try:
        req = {'Epoch': 1, 'metadata': {'compression': 'none'}, 'have_pages_file': True,
               'Resume': True, 'app_mf_exclude_committed_zero_pages': False}
        assert rpc('containerManager.KuasarPrepare', req, targets)[0] == 'prepared'
        phase = rpc('containerManager.KuasarDecide', {'Epoch': 1, 'Action': 'abort'})[0]
        for _ in range(10):
            if phase == 'aborted':
                break
            time.sleep(0.05)
            phase = rpc('containerManager.KuasarDecide', {'Epoch': 1, 'Action': 'query'})[0]
        assert phase == 'aborted'
        run('resume', alias)
    finally:
        for fd in targets:
            os.close(fd)


def args(fd, mtu=1400):
    return ['--kuasar-tap-fd=' + str(fd), '--kuasar-net=192.0.2.2/24,02:00:00:00:00:16,192.0.2.1,' + str(mtu)]


def restore(fd, mtu):
    with open('lower.raw', 'rb') as lower, open('upper.raw', 'r+b') as upper:
        flags = ['--kuasar-' + key + '-fd=' + str(f.fileno()) for key, f in (('lower', lower), ('upper', upper))]
        p = sp.run(opts + ['restore', '--detach', '--direct-io=off', '--background=true',
                           '--image-path=' + str(base / 'image')] + flags + args(fd, mtu) + [alias],
                   pass_fds=(lower.fileno(), upper.fileno(), fd), timeout=15,
                   stderr=sp.PIPE if mtu != 1400 else None)
        print('restore', p.returncode, (p.stderr or b'')[-230:])
        if mtu == 1400:
            p.check_returncode()
        else:
            assert p.returncode and b'network identity mismatch' in p.stderr


sp.run('ip link set lo up'.split(), check=True)
clients = []
try:
    fd = tap(0, IFF_VNET_HDR)
    invalid = run('run', '--detach', *args(fd), alias, fds=(fd,), check=False)
    os.close(fd)
    assert invalid.returncode and b'expected raw single-queue TAP' in invalid.stderr
    released(0)
    fd = tap(1)
    sock = socket.socket()
    sock.bind(('192.0.2.1', 8181))
    sock.listen(4)
    threading.Thread(target=peer, daemon=True).start()
    if int(sys.argv[2]):
        run('run', '--detach', args(fd)[0], '--kuasar-net=02:00:00:00:00:16', alias, fds=(fd,))
        run('exec', alias, '/test-init', 'pending')
        bad = run('kuasar-network', args(fd)[1].replace(':16,', ':17,'), alias, check=False)
        assert bad.returncode and b'MAC mismatch' in bad.stderr
        run('kuasar-network', args(fd)[1], alias)
    else:
        run('run', '--detach', *args(fd), alias, fds=(fd,))
    again = run('kuasar-network', args(fd)[1], alias, check=False)
    assert again.returncode and b'pending cold network' in again.stderr
    os.close(fd)
    with open('lower.raw', 'rb') as lower, open('upper.raw', 'r+b') as upper:
        run('kuasar-mount', '--lower-fd=' + str(lower.fileno()), '--upper-fd=' + str(upper.fileno()),
            alias, fds=(lower.fileno(), upper.fileno()))
    name = check(0, 'new', 1)
    abort()
    assert check(1, 'same', 1) == name
    capture()
    released(1)
    alias = 'ks-restored'
    fd = tap(2)
    restore(fd, 1390)
    os.close(fd)
    released(2)
    fd = tap(3)
    restore(fd, 1400)
    os.close(fd)
    assert check(2, 'error', 2) == name
    abort()
    assert check(3, 'same', 2) == name
    capture()
    released(3)
    alias = 'ks-third'
    fd = tap(4)
    restore(fd, 1499)
    os.close(fd)
    released(4)
    fd = tap(5)
    restore(fd, 1400)
    os.close(fd)
    assert check(4, 'error', 3) == name
    assert check(5, 'same', 3) == name
finally:
    run('delete', '--force', alias, check=False)
released(5)
assert not list((base / 'state').glob('runsc-*.sock'))
print('PASS')
