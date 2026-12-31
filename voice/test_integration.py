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
            self.assertEqual(f.getframerate(),24000);self.assertEqual(f.getnchannels(),1);self.assertEqual(f.getnframes(),12480)
        with tempfile.TemporaryDirectory() as d:
            p=pathlib.Path(d)/"test.wav";p.write_bytes(audio)
            self.assertEqual(len(asr.pcm(p)),8320)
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


class NarrationTests(unittest.TestCase):
    def test_padding_and_pauses(self):
        import numpy as np
        import engine
        padded = np.pad(np.full(2400, .2, np.float32), (2400, 4800))
        joined = engine.join_audio([(padded, 320), (padded, 500)])
        self.assertEqual(len(joined), 720 + 2 * 2400 + 320 * 24 + 960)
        self.assertTrue(np.all(joined[3120:10800] == 0))
        self.assertAlmostEqual(float(np.max(joined)), .2, places=5)

    def test_peaks_and_edges(self):
        import numpy as np
        import engine
        original = np.full(2400, 2., np.float32)
        original[500] = 1.
        audio = engine.join_audio([(original, 0)])
        self.assertAlmostEqual(float(audio.max()), .95, places=5)
        self.assertAlmostEqual(float(audio[500]), .475, places=5)
        self.assertEqual(audio[0], 0.)
        self.assertEqual(audio[-1], 0.)
        self.assertEqual(original[0], 2.)
        for bad in [np.zeros(2400), np.array([]), np.array([np.nan]), np.array([np.inf])]:
            with self.assertRaises(RuntimeError):
                engine.join_audio([(bad, 0)])

    def test_sentence_structure(self):
        import engine
        self.assertEqual(engine.narration("سلام، خوبی؟ خوبم.\nبریم!"),
                         [("سلام, خوبی?",320),("خوبم.",500),("بریم!",500)])
        text = "سلام و روز بخیر، برای تمرین امروز از جمله‌های کوتاه شروع کنیم."
        parts = engine.narration(text, 28)
        self.assertEqual(parts[0], ("سلام و روز بخیر,", 165))
        self.assertEqual(" ".join(x for x, _ in parts), engine.normalize(text))
        self.assertTrue(all(len(x)<=28 for x,_ in parts))
        self.assertEqual(engine.chunks("«سلام!» خوبی؟"), ['"سلام!"', "خوبی?"])

    def test_mixed(self):
        import engine
        self.assertEqual(engine.normalize("با Python و ChatGPT"), "با پایتون و چت جی پی تی")
        self.assertEqual(engine.normalize("Python English"), "Python English")
        self.assertEqual(engine.normalize("با MyPython"), "با MyPython")

    def test_numbers(self):
        import engine
        try:
            import num2fawords
        except ImportError:
            self.skipTest("num2fawords missing")
        self.assertEqual(engine.normalize("ساعت ۰۸:۳۰، ۲۵٫۵٪."), "ساعت هشت و نیم, بیست و پنج ممیز پنج درصد.")
        self.assertEqual(engine.normalize("کد ۰۱۲"), "کد صفر یک دو")
        self.assertEqual(engine.normalize("۱٬۲۰۰ تومان"), num2fawords.words(1200) + " تومان")

if __name__=="__main__":unittest.main()
