"""Exercise actual stdio MCP transport and synthesis, no stubs."""
import json, pathlib, subprocess, sys, tempfile, wave
root = pathlib.Path(__file__).resolve().parents[1]
model = sys.argv[1]
with tempfile.TemporaryDirectory() as tmp:
    paths = [pathlib.Path(tmp) / (v+".wav") for v in ("a","b")]
    text = "ساعت هشت و نیم، کلاس پایتون شروع می‌شود. آماده‌ای؟ امروز با هم یک برنامه می‌نویسیم."
    def call(name, **args):
        return {"method":"tools/call","params":{"name":name,"arguments":args}}
    req = [{"method":"initialize","params":{}},{"method":"tools/list"},call("list_models")]
    for i,p in enumerate(paths):
        req.append(call("generate_speech",text=text,model=model,
            voice=("human-d" if i==0 else "human-c") if model=="studio" else "mana",
            audio_filter="c" if i else "none",device="cpu",output=str(p)))
    if model=="fast":
        req.append(call("transcribe_audio",path=str(paths[0])))
    req.append(call("generate_speech",text="",model=model,output=str(paths[0])))
    data="\n".join(json.dumps(dict(r,jsonrpc="2.0",id=i)) for i,r in enumerate(req))+"\n"
    p=subprocess.run([sys.executable,str(root/"voice/voice.py"),"mcp"],input=data.encode(),stdout=subprocess.PIPE,check=True,timeout=1200)
    responses=[json.loads(line) for line in p.stdout.splitlines()]
    assert [r["id"] for r in responses]==list(range(len(req)))
    assert responses[0]["result"]["protocolVersion"]=="2024-11-05"
    schema=next(t["inputSchema"] for t in responses[1]["result"]["tools"] if t["name"]=="generate_speech")
    assert "audio_filter" in schema["properties"]
    for r in responses[2:-1]:
        assert not r["result"].get("isError"),r
    assert responses[-1]["result"]["isError"]
    for f in paths:
        with wave.open(str(f)) as w:
            assert w.getframerate()==24000 and w.getnframes()>2400
            print(model, f.name,w.getnframes()/24000)
    if model=="fast":
        result=json.loads(responses[-2]["result"]["content"][0]["text"])
        assert result["text"].strip()
    print("REAL MCP PASS",model)
