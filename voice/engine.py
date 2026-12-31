"""Offline speech engines; explicit installation, no inference-time downloads."""
import os, hashlib, urllib.request, re, unicodedata, pathlib, tempfile

ROOT = pathlib.Path(os.environ.get("LOCALAPPDATA", pathlib.Path.home()/".local/share")) / "NeveshtaVoice" / "models"
AVA_REV = "188fd27c7df8a3672f06ccc172885916256b87e6"
AVA = "https://raw.githubusercontent.com/mallahyari/tiny-ava/" + AVA_REV + "/demo/assets/"
ASSETS = {
    "tiny-ava-v2.onnx": ("tiny-ava-v2.onnx", "ae801508cd75ae8dae44c186a0c5c0af0f394e77"),
    "g2p_encoder.onnx": ("g2p/g2p_encoder.onnx", "4552ee4941dd67ff3e4adb26e5c47787cd947b21"),
    "g2p_decoder.onnx": ("g2p/g2p_decoder.onnx", "29d7ef2f6c8ca944d9ad655625e1d194a3b757a2"),
    "lexicon_en.tsv": ("lexicon_en.tsv", "7d74d35e416140428fcab093aa37a43b0279548d"),
}
STUDIO_REPO = "ramin-mahmoodi/Chatterbox-Persian-Expressive"
STUDIO_REV = "036bc77f73899e38a068c011ab554ae4b073e77b"
SYMBOLS = "<pad> <bos> <eos> <sp> <unk> , . ? ! ; : \" ' ( ) — … p b t d k ɡ f v θ ð s z ʃ ʒ h m n ŋ l ɹ j w tʃ dʒ ɾ ʔ q x r ə ɐ ɚ ᵻ ɪ i iː ɛ æ ʌ ɑː ɔ ɔː ʊ uː ɜː eɪ aɪ ɔɪ oʊ aʊ iə oː ɑːɹ ɔːɹ oːɹ ɪɹ ɛɹ ʊɹ aɪɚ aɪə əl n̩ a e o u ɑ".split()
IDS = {s:i for i,s in enumerate(SYMBOLS)}
PHONES = set(SYMBOLS[17:])
VOWELS = set(SYMBOLS[46:])
PUNCT = set(SYMBOLS[5:17])
MAP = dict(zip("aAeoiupbtdkgq?fvszSZ;x hCjmnlry".replace(" ",""),"a ɑ e o i u p b t d k ɡ q ʔ f v s z ʃ ʒ ʒ x h tʃ dʒ m n l r j".split()))
VOICES = {"mana":2,"parisa":0,"maya":3}

def git_blob_hash(data):
    return hashlib.sha1(f"blob {len(data)}\0".encode()+data).hexdigest()

def install_fast():
    ROOT.mkdir(parents=True,exist_ok=True)
    for name,(path,digest) in ASSETS.items():
        dest=ROOT/name
        if dest.exists() and git_blob_hash(dest.read_bytes())==digest:
            continue
        with urllib.request.urlopen(AVA+path,timeout=120) as response:
            data=response.read(45_000_001)
        if git_blob_hash(data)!=digest:
            raise RuntimeError("Asset integrity check failed: "+name)
        with tempfile.NamedTemporaryFile(dir=ROOT,delete=False) as temp:
            temp.write(data)
        os.replace(temp.name,dest)

# CC0 ManaTTS reference recordings; see docs/narration-fa.md.
HUMAN_PRESETS = {"human-c": "169-9", "human-d": "379-46"}
HUMAN_REV = "5ee92110143b01cdf46ee27e0df1cb7ebb39a7f0"
HUMAN_ARCHIVE = "15ff8f08b433698c13b79aa2c88fbb77ec94487b"

def human_path(voice):
    return ROOT / ("manatts-" + HUMAN_PRESETS[voice] + ".wav")

def human_ready():
    import wave
    try:
        for name in HUMAN_PRESETS:
            with wave.open(str(human_path(name)), "rb") as f:
                if not (f.getframerate()==44100 and f.getnchannels()==1 and f.getsampwidth()==2 and 5<=f.getnframes()/44100<=10):
                    return False
        return True
    except (OSError, EOFError, wave.Error):
        return False

def install_human():
    import io, zipfile
    import numpy as np
    from scipy.io import wavfile
    if human_ready():
        return
    ROOT.mkdir(parents=True,exist_ok=True)
    url = "https://raw.githubusercontent.com/MahtaFetrat/ManaTTS-Persian-Speech-Dataset/" + HUMAN_REV + "/sample_data/data.zip"
    with urllib.request.urlopen(url,timeout=120) as response:
        payload=response.read(17422496)
    if len(payload)!=17422495 or git_blob_hash(payload)!=HUMAN_ARCHIVE:
        raise RuntimeError("Reference archive integrity check failed")
    with zipfile.ZipFile(io.BytesIO(payload)) as archive:
        for name, clip in HUMAN_PRESETS.items():
            member=next(m for m in archive.infolist() if pathlib.PurePosixPath(m.filename).name==clip+".wav")
            if member.file_size>6000000:
                raise ValueError("Unexpected reference size")
            rate,samples=wavfile.read(io.BytesIO(archive.read(member)))
            y=samples.astype(np.float64)
            if samples.dtype.kind=="i":
                y/=float(2**(8*samples.itemsize-1))
            if y.ndim==2:
                y=y.mean(axis=1)
            peak=float(np.max(abs(y)))
            if rate!=44100 or not 5<=len(y)/rate<=10 or not np.isfinite(y).all() or peak<.01 or peak>=.999:
                raise ValueError("Invalid reference recording")
            with tempfile.NamedTemporaryFile(dir=ROOT,delete=False) as tmp:
                path=pathlib.Path(tmp.name)
            try:
                wavfile.write(path,rate,np.rint(y*(26000/peak)).astype("<i2"))
                os.replace(path,human_path(name))
            finally:
                path.unlink(missing_ok=True)

def install_studio():
    from huggingface_hub import hf_hub_download
    from chatterbox.mtl_tts import ChatterboxMultilingualTTS
    hf_hub_download(STUDIO_REPO,"t3_fa_expressive.safetensors",revision=STUDIO_REV)
    ChatterboxMultilingualTTS.from_pretrained(device="cpu")
    install_human()

# Pronunciation hints are whole tokens and only apply in Persian passages.
PERSIAN_NAMES = {
    "chatgpt": "چت جی پی تی", "github": "گیت هاب", "python": "پایتون",
    "english": "اینگلیش", "api": "اِی پی آی", "mcp": "اِم سی پی",
    "gpu": "جی پی یو", "cpu": "سی پی یو", "openai": "اوپن اِی آی",
    "javascript": "جاوا اسکریپت", "typescript": "تایپ اسکریپت",
    "react": "ری اکت", "windows": "ویندوز", "neveshta": "نوشتا",
}
DIGITS = "صفر یک دو سه چهار پنج شش هفت هشت نه".split()


def read_number(match):
    from num2fawords import words
    raw = match.group()
    if ":" in raw:
        hour, minute = map(int, raw.split(":"))
        first = words(hour) if hour else "صفر"
        if not minute:
            return first
        return first + (" و نیم" if minute == 30 else " و " + words(minute) + " دقیقه")
    raw = raw.replace(",", "").replace("٬", "").replace("٫", ".")
    whole, _, fraction = raw.partition(".")
    def spell(digits):
        return " ".join(DIGITS[int(x)] for x in digits)
    if whole.startswith("0") or len(whole) > 12:
        value = spell(whole)
    else:
        value = words(int(whole))
    if fraction:
        value += " ممیز " + spell(fraction)
    return value


def normalize(text):
    text = unicodedata.normalize("NFC", text).translate(str.maketrans("يىكة،؟؛«»", "ییکه,?;\"\"")).strip()
    if re.search("[آ-ی]", text):
        text = re.sub(r"(?<![A-Za-z0-9_])[A-Za-z]+(?![A-Za-z0-9_])",
                      lambda m: PERSIAN_NAMES.get(m.group().lower(), m.group()), text)
    text = re.sub(r"\d", lambda m: str(int(m.group())), text)
    text = re.sub(r"(?<=\d)[ \t]*[%٪]", " درصد", text)
    text = re.sub(r"(?<![\d:])(?:[01]?\d|2[0-3]):[0-5]\d(?![\d:])|"
                  r"(?:\d{1,3}(?:[٬,]\d{3})+(?!\d)|\d+)(?:[.٫]\d+)?",
                  lambda m: " " + read_number(m) + " ", text)
    text = re.sub(r"[ \t]+", " ", text)
    return re.sub(r" +([,.!?;:])", r"\1", text).strip()


def narration(text, limit=120):
    """Plan bounded phrases and desired total inter-phrase silence in ms."""
    result = []
    for line in normalize(text).splitlines():
        start = len(result)
        for part in re.split(r'(?<=[.!?…])\s+|(?<=[.!?…]")\s+', line.strip()):
            words = part.split()
            while words:
                size = cut = soft = 0
                for word in words:
                    size += len(word) + bool(cut)
                    if size > limit:
                        break
                    cut += 1
                    if word.endswith((",", ";", ":")) and size >= limit // 3:
                        soft = cut
                if not cut:
                    raise ValueError("A word exceeds the supported chunk length")
                if cut < len(words):
                    if soft:
                        cut = soft
                    elif len(words) - cut == 1 and cut > 3:
                        cut -= 2
                phrase = " ".join(words[:cut])
                words = words[cut:]
                if not any(ch.isalnum() for ch in phrase):
                    continue
                ending = phrase.rstrip('"»)]')
                pause = 320 if ending.endswith((".", "!", "?", "…")) else (
                    165 if ending.endswith((",", ":", ";")) else 65)
                result.append((phrase, pause))
        if len(result) > start:
            result[-1] = (result[-1][0], 500)
    return result


def studio_narration(text, natural):
    if natural:
        normalized = normalize(text)
        if len(normalized)<=120 and any(c.isalnum() for c in normalized):
            return [(" ".join(normalized.split()),0)]
    return narration(text)


def warm_audio(audio):
    """Optional C filter, no pitch correction or time modification."""
    import numpy as np
    from scipy import signal, ndimage
    if len(audio)<32:
        return audio
    def filt(x,hz,kind):
        return signal.sosfiltfilt(signal.butter(2,hz,kind,fs=24000,output="sos"),x)
    def smooth(x,ms):
        return ndimage.uniform_filter1d(x,int(24*ms))
    def env(x):
        return 20*np.log10(np.sqrt(np.maximum(0,smooth(x*x,24)))+1e-12)
    x=filt(audio.astype(np.float64),70,"highpass")
    level=env(x)
    gate=smooth(ndimage.minimum_filter1d(np.clip((-40-level)/20,0,1),960),30)
    low=filt(x,3400,"lowpass")
    high=x-low
    amount=smooth(np.clip((-(env(high)-level)-3)/12,.22,1),20)
    y=filt((low+high*10**(-7*amount/20))*10**(-15*gate/20),8000,"lowpass")
    peak=float(np.max(abs(y)))
    if peak>.95:
        y*=.95/peak
    return y.astype(np.float32)


def chunks(text, limit=120):
    return [s for s, _ in narration(text, limit)]


def join_audio(segments):
    """24 kHz mono. Retain internal breathing, trim only quiet outer padding."""
    import numpy as np
    parts = []
    previous_tail = pause = 0
    for samples, pause_ms in segments:
        audio = np.asarray(samples, dtype=np.float32).reshape(-1)
        if not audio.size or not np.isfinite(audio).all():
            raise RuntimeError("Invalid model audio")
        active = np.flatnonzero(np.abs(audio) > 0.0001)
        if not active.size:
            raise RuntimeError("Silent model audio")
        head = min(int(active[0]), 720)
        tail = min(len(audio) - int(active[-1]) - 1, 960)
        audio = audio[active[0]-head:active[-1]+1+tail].copy()
        # Smooth abrupt waveform edges without crossfading adjacent words.
        n = min(72, len(audio) // 2)
        if n:
            ramp = np.linspace(0, 1, n, dtype=np.float32)
            audio[:n] *= ramp
            audio[-n:] *= ramp[::-1]
        if parts:
            parts.append(np.zeros(max(0, pause - previous_tail - head), dtype=np.float32))
        parts.append(audio)
        previous_tail, pause = tail, pause_ms * 24
    if not parts:
        raise ValueError("No readable speech")
    audio = np.concatenate(parts)
    peak = float(np.max(np.abs(audio)))
    if peak > .95:
        audio *= .95 / peak
    return audio


def fa_units(repr1):
    for word in repr1.split():
        stem,sep,ez=word.rpartition("-")
        if not sep or ez not in ("e","ye"):
            stem,ez=word,""
        stem=stem.replace("-","").replace("zh","Z")
        if stem.startswith("?") and len(stem)>1 and stem[1] in "aAeoiu":stem=stem[1:]
        phones=[(MAP[c],0) for c in stem if c in MAP]
        for j in range(len(phones)-1,-1,-1):
            if phones[j][0] in VOWELS:
                phones[j]=(phones[j][0],1);break
        phones.extend((MAP[c],2 if MAP[c] in VOWELS else 0) for c in ez if c in MAP)
        if phones:yield phones

class Fast:
    def __init__(self):
        import numpy as np
        import onnxruntime as ort
        self.np=np
        options=ort.SessionOptions(); options.intra_op_num_threads=4
        sess=lambda name:ort.InferenceSession(str(ROOT/name),sess_options=options,providers=["CPUExecutionProvider"])
        self.enc=sess("g2p_encoder.onnx");self.dec=sess("g2p_decoder.onnx");self.tts=sess("tiny-ava-v2.onnx")
        self.lex=dict(line.strip().split("\t",1) for line in (ROOT/"lexicon_en.tsv").open(encoding="utf-8") if "\t" in line)
    def g2p(self,text):
        np=self.np
        ids=np.array([[b+3 for b in text.encode("utf-8")]+[1]],dtype=np.int64)
        mask=np.ones_like(ids)
        hidden=self.enc.run(["encoder_hidden_states"],{"input_ids":ids,"attention_mask":mask})[0]
        out=[0]
        for _ in range(256):
            logits=self.dec.run(["logits"],{"decoder_input_ids":np.array([out],dtype=np.int64),"encoder_hidden_states":hidden,"encoder_attention_mask":mask})[0]
            token=int(logits[0,-1].argmax())
            if token==1:break
            out.append(token)
        else:raise RuntimeError("Phoneme decoder exceeded limit")
        return bytes(i-3 for i in out if 3<=i<=258).decode("utf-8",errors="replace")
    def phonemes(self,text):
        units=[("<bos>",0)]
        for piece in re.findall(r"[A-Za-z]+(?:'[A-Za-z]+)?|[^A-Za-z\s,.!?;:\"()—…]+(?: +[^A-Za-z\s,.!?;:\"()—…]+)*|[,.!?;:\"()—…]",text):
            if piece in PUNCT:units.append((piece,0));continue
            if re.fullmatch(r"[A-Za-z]+(?:'[A-Za-z]+)?",piece):
                raw=self.lex.get(piece.lower())
                if not raw: raise ValueError("Unknown English pronunciation: "+piece)
                words=[[(p.lstrip("ˈˌ"),1 if p.startswith("ˈ") else 2 if p.startswith("ˌ") else 0) for p in raw.split()]]
            else:words=fa_units(self.g2p(piece))
            for word in words:
                if units[-1][0] in PHONES:units.append(("<sp>",0))
                units.extend((p,s) for p,s in word if p in PHONES)
        if not any(p in PHONES for p,_ in units):raise ValueError("No pronounceable text")
        units.append(("<eos>",0))
        return [IDS[p] for p,_ in units],[s for _,s in units]
    def synth(self,text,voice,speed,pitch,emotion):
        np=self.np
        ids,stress=self.phonemes(text)
        i=lambda x:np.asarray(x,dtype=np.int64)
        f=lambda x:np.asarray(x,dtype=np.float32)
        return self.tts.run(["audio"],{"tokens":i([ids]),"stress":i([stress]),"voice":i([VOICES[voice]]),"speed":f([speed]),"pitch_shift":f([pitch]),"pitch_range":f([1.05])})[0].reshape(-1)

class Studio:
    def __init__(self,device):
        os.environ["HF_HUB_OFFLINE"]="1"
        import torch
        from chatterbox.mtl_tts import ChatterboxMultilingualTTS
        from safetensors.torch import load_file
        from huggingface_hub import hf_hub_download
        if device=="auto":device="cuda" if torch.cuda.is_available() else "cpu"
        self.model=ChatterboxMultilingualTTS.from_pretrained(device=device)
        path=hf_hub_download(STUDIO_REPO,"t3_fa_expressive.safetensors",revision=STUDIO_REV,local_files_only=True)
        self.model.t3.load_state_dict(load_file(path,device="cpu"),strict=True)
        self.model.t3.eval()
        self.builtin = self.model.conds
    def synth(self,text,reference,speed,pitch,emotion,natural=False):
        if speed!=1 or pitch!=0:raise ValueError("Studio supports emotion, not speed or pitch adjustment")
        if reference is None and self.builtin is None:
            raise RuntimeError("Missing Chatterbox default voice (conds.pt). Run Studio setup.")
        # Chatterbox replaces its conditioning when given a WAV. Never let a
        # subsequent request in the same MCP process inherit a custom voice.
        self.model.conds = self.builtin
        try:
            return self.model.generate(text,language_id=None,audio_prompt_path=reference,exaggeration=emotion,cfg_weight=.32 if natural else .5,temperature=.64 if natural else .6,repetition_penalty=1.6).detach().cpu().numpy().reshape(-1)
        finally:
            self.model.conds = self.builtin
