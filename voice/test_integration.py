import io,json,os,pathlib,subprocess,sys,tempfile,unittest,wave
from unittest import mock
import engine,voice,asr

class Integration(unittest.TestCase):
    def test_mcp_wire(self):
        requests=[{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}},
                  {"jsonrpc":"2.0","id":2,"method":"tools/list"},
                  {"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"generate_speech","arguments":{"text":"","output":"never.wav"}}}]
        p=subprocess.run([sys.executable,str(pathlib.Path(voice.__file__)),"mcp"],input="\n".join(map(json.dumps,requests))+"\n",text=True,capture_output=True,check=True)
        a,b,c=map(json.loads,p.stdout.splitlines())
        self.assertEqual(a["result"]["protocolVersion"],"2024-11-05")
        self.assertEqual({t["name"] for t in b["result"]["tools"]},{"list_models","generate_speech","transcribe_audio"})
        self.assertTrue(c["result"]["isError"])
    def test_windows_legacy_encoding(self):
        # Outer JSON remains ASCII even when the response contains Farsi.
        code="import json; print(json.dumps({'text':'سلام'},ensure_ascii=True))"
        p=subprocess.run([sys.executable,"-c",code],env={**os.environ,"PYTHONIOENCODING":"cp1252"},capture_output=True,check=True)
        self.assertEqual(json.loads(p.stdout)["text"],"سلام")
    def test_wav_roundtrip(self):
        import numpy as np
        class Fake:
            def synth(self,*args):return np.ones(2400,dtype=np.float32)*.1
        with mock.patch.dict(voice.ENGINES,{},clear=True),mock.patch.object(engine,"Fast",return_value=Fake()):
            audio=voice.generate({"text":"سلام! خوبی؟"})
        with wave.open(io.BytesIO(audio)) as f:
            self.assertEqual(f.getframerate(),24000);self.assertEqual(f.getnchannels(),1);self.assertEqual(f.getnframes(),7200)
        with tempfile.TemporaryDirectory() as d:
            p=pathlib.Path(d)/"test.wav";p.write_bytes(audio)
            self.assertEqual(len(asr.pcm(p)),4800)
    def test_mp3_actual_encoder(self):
        import shutil,types
        ffmpeg=shutil.which("ffmpeg")
        if not ffmpeg:
            try:import imageio_ffmpeg
            except ImportError:self.skipTest("FFmpeg absent")
            ffmpeg=imageio_ffmpeg.get_ffmpeg_exe()
        buf=io.BytesIO()
        with wave.open(buf,"wb") as w:
            w.setparams((1,2,24000,0,"NONE","not compressed"));w.writeframes(bytes(48000))
        with mock.patch.dict(sys.modules,{"imageio_ffmpeg":types.SimpleNamespace(get_ffmpeg_exe=lambda:ffmpeg)}):
            result=voice.encode_mp3(buf.getvalue())
        self.assertGreater(len(result),1000)
        subprocess.run([ffmpeg,"-v","error","-f","mp3","-i","pipe:0","-f","null","-"],input=result,check=True,capture_output=True)
    def test_consent(self):
        with self.assertRaises(ValueError):voice.generate({"model":"studio","text":"سلام","reference":"missing.wav"})
    def test_audio_invalid(self):
        with tempfile.TemporaryDirectory() as d:
            p=pathlib.Path(d)/"bad.wav"
            with wave.open(str(p),"wb") as w:
                w.setparams((1,1,16000,0,"NONE","not compressed"));w.writeframes(bytes(100))
            with self.assertRaises(ValueError):asr.pcm(p)
    def test_normalize_numbers(self):
        import types
        with mock.patch.dict(sys.modules,{"num2fawords":types.SimpleNamespace(words=lambda n:"بیست" if n==20 else str(n))}):
            self.assertEqual(engine.normalize("۲۰"),"بیست")
if __name__=="__main__":unittest.main()
