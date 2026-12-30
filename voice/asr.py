"""TinyASR single-thread WASM offline transcription (agent CLI)."""
import gzip
import pathlib
import tempfile
import subprocess
import time
import json
import wave

def assets():
    install=pathlib.Path(__file__).resolve().parent.parent
    if (install/"app"/"tinyasr.wasm").is_file():return install/"app",None
    tmp=tempfile.TemporaryDirectory()
    try:
        subprocess.run([str(install/"Neveshta.exe"),"--extract"],cwd=tmp.name,check=True,timeout=60)
        return pathlib.Path(tmp.name)/"app",tmp
    except Exception:
        tmp.cleanup();raise

def pcm(path):
    import numpy as np
    path=pathlib.Path(path).resolve(strict=True)
    with wave.open(str(path),"rb") as f:
        rate=f.getframerate()
        if f.getsampwidth()!=2 or not 1<=f.getnchannels()<=8 or not 8000<=rate<=192000:
            raise ValueError("Use 16-bit PCM WAV, 8–192 kHz")
        if f.getnframes()>rate*1800:raise ValueError("File exceeds 30 minutes")
        data=np.frombuffer(f.readframes(f.getnframes()),dtype="<i2").astype(np.float32).reshape(-1,f.getnchannels()).mean(axis=1)/32768
    if not data.size:raise ValueError("Empty audio")
    if rate!=16000:
        from scipy.signal import resample_poly
        import math
        g=math.gcd(rate,16000);data=resample_poly(data,16000//g,rate//g)
    return data.astype("<f4")

def transcribe(path):
    import wasmtime as wt
    data=pcm(path)
    root,tmp=assets()
    try:
        store=wt.Store()
        wasm=wt.Module.from_file(store.engine,str(root/"tinyasr.wasm"))
        linker=wt.Linker(store.engine)
        linker.define(store,"env","now",wt.Func(store,wt.FuncType([], [wt.ValType.f64()]),time.monotonic))
        ex=linker.instantiate(store,wasm).exports(store)
        mem=ex["memory"]
        def call(name,*args):return ex["tinyasr_"+name](store,*args)
        def put(b):
            p=call("alloc",len(b));mem.write(store,b,p);return p,len(b)
        def free(a):call("dealloc",*a)
        def string(p):
            if not p:return ""
            # Bound decoding; read in blocks without copying whole WASM memory.
            out=bytearray()
            for off in range(p,min(mem.data_len(store),p+4_000_000),4096):
                b=bytes(mem.read(store,off,min(off+4096,mem.data_len(store))))
                if b"\0" in b:return (out+b.split(b"\0",1)[0]).decode("utf-8")
                out.extend(b)
            raise RuntimeError("Unterminated recognizer result")
        a=put(gzip.decompress((root/"fa.tzf.gz").read_bytes()))
        v=put(gzip.decompress((root/"silero_vad.onnx.gz").read_bytes()))
        err=put(bytes(512));lang=put(b"fa\0")
        m=call("load",*a,*v,*err)
        free(a);free(v)
        if not m:raise RuntimeError(string(err[0]))
        f=call("file_new",m,lang[0],4,*err)
        if not f:raise RuntimeError(string(err[0]))
        free(lang);free(err)
        result=[]
        def drain():
            while True:
                p=call("file_next",f)
                if not p:return
                result.extend(json.loads(string(p)))
        try:
            for start in range(0,len(data),16000):
                ch=data[start:start+16000];p,n=put(ch.tobytes())
                try:call("file_push",f,p,len(ch))
                finally:free((p,n))
                drain()
            call("file_finish",f);drain()
            text=""
            for w in result:
                if text and not w.get("join") and not w["text"].startswith("\n"):text+=" "
                text+=w["text"]
            return {"text":text,"language":"fa","duration":len(data)/16000}
        finally:call("file_free",f)
    finally:
        if tmp:tmp.cleanup()
