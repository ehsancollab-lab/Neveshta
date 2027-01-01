"use strict";
// Index ADTS frames in bounded reads. Never split the compressed payload of a frame.
async function indexAAC(blob, seconds, cancelled = () => false) {
  const rates = [96000, 88200, 64000, 48000, 44100, 32000, 24000, 22050, 16000, 12000, 11025, 8000, 7350];
  const parts = [];
  let pos = 0, start = 0, elapsed = 0, from = 0;
  if (!Number.isFinite(seconds) || seconds <= 0) throw Error("Invalid AAC interval");
  while (pos < blob.size) {
    if (cancelled()) return [];
    const base = pos;
    const bytes = new Uint8Array(await blob.slice(base, base + 1024 * 1024 + 10).arrayBuffer());
    while (pos < blob.size && pos - base < 1024 * 1024) {
      const i = pos - base;
      if (i + 10 <= bytes.length && bytes[i] === 73 && bytes[i + 1] === 68 && bytes[i + 2] === 51) {
        const size = bytes.slice(i + 6, i + 10).reduce((n, b) => n * 128 + (b & 127), 0);
        pos += 10 + size + ((bytes[i + 5] & 16) ? 10 : 0);
        if (pos > blob.size) throw Error("Incomplete ID3 tag");
        if (!elapsed) start = pos;
        continue;
      }
      const rate = rates[(bytes[i + 2] >> 2) & 15];
      const length = ((bytes[i + 3] & 3) << 11) | (bytes[i + 4] << 3) | (bytes[i + 5] >> 5);
      if (i + 7 > bytes.length || bytes[i] !== 255 || (bytes[i + 1] & 246) !== 240 ||
          !rate || length <= ((bytes[i + 1] & 1) ? 7 : 9) || pos + length > blob.size) {
        throw Error("Invalid ADTS frame at " + pos);
      }
      pos += length;
      elapsed += 1024 * (1 + (bytes[i + 6] & 3)) / rate;
      if (elapsed - from >= seconds || pos === blob.size) {
        parts.push({ start, end: pos, from, to: elapsed });
        start = pos;
        from = elapsed;
      }
    }
  }
  if (elapsed > from) parts.push({ start, end: pos, from, to: elapsed });
  if (!parts.length) throw Error("No AAC frames");
  return parts;
}
if (typeof module !== "undefined") module.exports = indexAAC;
