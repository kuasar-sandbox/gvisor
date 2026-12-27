import sys
import array
import json
import os
from pathlib import Path
import re
import socket
import subprocess as sp
import time

from holdmap import parse

if not __debug__:
    raise RuntimeError("run without -O")

base=Path.cwd()
for directory in ("empty","state","image"):
    (base/directory).mkdir()
cfg={
    "ociVersion":"1.0.2",
    "root":{"path":str(base/"empty"),"readonly":True},
    "annotations":{"dev.kuasar.sandbox.root":"v1","dev.gvisor.spec.rootfs.type":"erofs","dev.gvisor.spec.rootfs.source":str(base/"bundle.raw")},
    "process":{"args":["/test-init","wait"],"cwd":"/","capabilities":{k:["CAP_SYS_ADMIN","CAP_DAC_OVERRIDE"] for k in ["effective","bounding","permitted"]},"user":{"uid":0,"gid":0},"env":["PATH=/sysroot/bin"]},
    "linux":{"resources":{"memory":{"limit":512*1024**2}},
             "namespaces":[{"type":n} for n in ("mount","pid","uts","ipc","network")]},
}
Path("config.json").write_text(json.dumps(cfg))
opts=[str(Path(sys.argv[1]).resolve()),"--root="+str(base/"state"),"--platform=systrap",
      "--network=none","--ignore-cgroups","--overlay2=none","--directfs=false",
      "--debug","--debug-log="+str(base/"log")]
alias="ks-initial"
binary="/sysroot/bin/probe"


def run(*args, fds=(), check=True):
    done=sp.run(opts+list(args), capture_output=True, timeout=20, pass_fds=fds)
    if check and done.returncode:
        print("FAILED",args,done.returncode,done.stderr[-400:])
        done.check_returncode()
    return done


def rpc(method,args,files=(),error=None):
    with socket.socket(socket.AF_UNIX,socket.SOCK_STREAM) as conn:
        conn.settimeout(12)
        conn.connect(str(base/"state"/("runsc-"+alias+".sock")))
        body=json.dumps({"method":method,"arg":args}).encode()
        rights=[(socket.SOL_SOCKET,socket.SCM_RIGHTS,array.array("i",files))] if files else []
        assert conn.sendmsg([body],rights)==len(body)
        raw,anc,flags,_=conn.recvmsg(65536,socket.CMSG_SPACE(128))
        assert not flags & socket.MSG_CTRUNC
        while True:
            try:
                reply=json.loads(raw)
                break
            except json.JSONDecodeError:
                chunk=conn.recv(65536)
                assert chunk and len(raw)<1024*1024
                raw+=chunk
        fds=[]
        for level,typ,data in anc:
            if level==socket.SOL_SOCKET and typ==socket.SCM_RIGHTS:
                items=array.array("i")
                items.frombytes(data)
                fds.extend(items)
        print(method,str(reply)[:320])
        if error:
            assert not reply["success"] and error in reply["err"] and not fds
        else:
            assert reply["success"], str(reply)[:320]
        return reply["result"],fds


def attach(handles,error=None):
    args={"ContainerID":alias,"FsType":"kuasar-root","Destination":"/sysroot"}
    if len(handles) != 2:
        rpc("containerManager.Mount",args,handles,error)
        return
    p=run("kuasar-mount","--lower-fd="+str(handles[0]),"--upper-fd="+str(handles[1]),alias,fds=handles,check=False)
    print("mount",p.returncode,p.stderr[-210:])
    if error:
        assert p.returncode and error.encode() in p.stderr
    else:
        p.check_returncode()


def check_task(phase):
    start=time.time_ns()
    realtime,vdso=map(int,run("exec",alias,binary,"time").stdout.split())
    end=time.time_ns()
    print("realtime",start,realtime,vdso,end,"window_ns",end-start)
    assert start <= realtime <= end and start <= vdso <= end
    task=run("exec",alias,binary,"check").stdout
    print(phase,alias,"environment and PID 1 fd numbers",task)
    assert re.fullmatch(b"KSTAG=[0-9a-f]{32}\x00 0 1 2",task)
    return task


def capture():
    run("pause",alias)
    _,(usage,live)=rpc("Usage.UsageFD",{"Version":1})
    targets=[os.memfd_create(name) for name in ("execution","metadata","pages")]
    try:
        req={"Epoch":1,"metadata":{"compression":"none"},"have_pages_file":True,
             "Resume":True,"app_mf_exclude_committed_zero_pages":False}
        assert rpc("containerManager.KuasarPrepare",req,targets)[0]=="prepared"
        assert rpc("containerManager.KuasarDecide",{"Epoch":1,"Action":"retire"})[0]=="retiring"
        run("delete","--force",alias)
        state,meta,payload=[os.pread(fd,os.fstat(fd).st_size,0) for fd in targets]
        assert state and meta and not payload
        print("capture state, metadata, pages stream",len(state),len(meta),len(payload))
        Path("image/checkpoint.img").write_bytes(state)
        Path("image/pages_meta.img").write_bytes(meta)
        ranges,vvar=parse(meta)
        with open("image/pages.img","xb") as out:
            for stream,size,off,parent in ranges:
                assert stream==out.tell() and parent in (-1,-2)
                data=os.pread(live,size,off) if parent==-1 else vvar
                assert len(data)==size
                out.write(data)
            print("materialized retained pages including VVAR",out.tell())
    finally:
        for fd in [usage,live]+targets:
            os.close(fd)


def restore(lo,up,dirfd):
    args=["restore","--detach","--direct-io=off","--background=true","--image-path="+"/proc/self/fd/"+str(dirfd)]
    for pair,error in [((),"both image handles"),((lo,),"distinct non-stdio"),
                       ((up,lo),"incompatible access"),((lo,up),None)]:
        flags=["--kuasar-"+key+"-fd="+str(raw) for key,raw in zip(("lower","upper"),pair)]
        p=sp.run(opts+args+flags+[alias],capture_output=error is not None,pass_fds=pair+(dirfd,),timeout=12)
        print("restore",alias,flags,p.returncode,(p.stderr or b'')[-230:])
        if error is None:
            p.check_returncode()
        else:
            assert p.returncode!=0 and error.encode() in p.stderr


before=Path("/proc/self/mountinfo").read_bytes()
try:
    sp.run(opts+["run","--detach",alias],timeout=20,check=True)
    time.sleep(.04)
    early=run("exec",alias,binary,"echo","premature",check=False)
    print("before attach",early.returncode,early.stderr[-230:])
    assert early.returncode and b"no such file or directory" in early.stderr
    with open("lower.raw","rb") as lower,open("upper.raw","r+b") as upper:
        lo,up=lower.fileno(),upper.fileno()
        attach([lo],"requires 2 FDs")
        attach([up,lo],"incompatible access")
        with open("lower.raw","r+b") as same:
            attach([lo,same.fileno()],"aliased backing file")
        attach([lo,up])
        attach([lo,up],"fresh root container")
    time.sleep(.09)
    name=check_task("before save")
    run("exec",alias,binary,"isolate")
    run("exec",alias,binary,"write")
    assert run("exec",alias,binary,"read").stdout==b"42"
    capture()
    alias="ks-restored"
    with open("lower.raw","rb") as lower,open("upper.raw","r+b") as upper:
        lo,up=lower.fileno(),upper.fileno()
        dirfd=os.open("image",os.O_PATH|os.O_DIRECTORY)
        try:
            restore(lo,up,dirfd)
        finally:
            os.close(dirfd)
        assert check_task("after restore")==name
        assert run("exec",alias,binary,"read").stdout==b"42"
        print("read after restore: 42")
        run("exec",alias,binary,"isolate")
        attach([lo,up],"fresh root container")
finally:
    run("delete","--force",alias,check=False)
assert not list((base/"state").glob("runsc-*.sock"))
assert before==Path("/proc/self/mountinfo").read_bytes()
print("DELAYED_ROOT_AND_REBIND_OK")

