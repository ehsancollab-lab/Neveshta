"""Generate comparable public test clips, with no personal voice or text."""
import io
import json
from pathlib import Path
import sys
import wave

import numpy as np

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "voice"))
import engine
import voice

text = "ساعت ۸:۳۰، کلاس Python شروع می‌شود.\nآماده‌ای؟ امروز با هم یک برنامه می‌نویسیم."
model = sys.argv[1]
assert model in ("fast", "studio")
folder = Path("narration")
folder.mkdir(exist_ok=True)
clip = folder / (model + ".wav")
request = {"text": text, "model": model, "device": "cpu"}
if model == "studio":
    request.update(reference="candidate/reference.wav", consent=True)
data = voice.generate(request)
with wave.open(io.BytesIO(data)) as f:
    assert (f.getframerate(), f.getsampwidth(), f.getnchannels()) == (24000, 2, 1)
    audio = np.frombuffer(f.readframes(f.getnframes()), dtype="<i2").astype(float) / 32768
peak = float(np.abs(audio).max())
rms = float(np.sqrt(np.mean(audio**2)))
seconds = len(audio) / 24000
print(f"NARRATION {model} duration={seconds:.2f}s peak={peak:.4f} rms={rms:.4f}")
assert 2 < seconds < 90 and .01 < peak <= .951 and rms > .001
clip.write_bytes(data)
report = dict(text=text, plan=engine.narration(text), seconds=seconds, peak=peak, rms=rms)
if model == "fast":
    from asr import transcribe
    report["asr"] = transcribe(clip)["text"]
    assert report["asr"].strip()
    print("ASR:", ascii(report["asr"]))
(folder / (model + ".json")).write_text(json.dumps(report, ensure_ascii=False, indent=2), encoding="utf-8")
