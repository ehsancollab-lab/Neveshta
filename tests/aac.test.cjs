const test = require("node:test");
const assert = require("node:assert/strict");
const indexAAC = require("../app/aac.js");

// An ADTS header with 48 kHz stereo and one raw data block.
function frame(length = 263) {
  const b = Buffer.alloc(length);
  b.set([0xff, 0xf1, 0x4c, 0x80 | (length >> 11), (length >> 3) & 255, ((length & 7) << 5) | 31, 0xfc]);
  return b;
}

test("ADTS windows cover the file exactly across unaligned scanner reads", async () => {
  const count = 9011;
  const f = frame();
  const data = new Blob(Array(count).fill(f));
  let largest = 0;
  const source = {
    size: data.size,
    slice(a, b) {
      largest = Math.max(largest, b - a);
      return data.slice(a, b);
    },
  };
  const parts = await indexAAC(source, 60);
  assert.equal(parts.length, 4);
  assert.ok(largest <= 1024 * 1024 + 10);
  let offset = 0;
  for (const part of parts) {
    assert.equal(part.start, offset);
    assert.equal(part.end % f.length, 0);
    assert.ok(part.to > part.from && part.to - part.from < 60.022);
    offset = part.end;
  }
  assert.equal(offset, data.size);
  assert.ok(Math.abs(parts.at(-1).to - count * 1024 / 48000) < 1e-6);
});

test("leading ID3, partial last second and cancellation", async () => {
  const data = new Blob([Buffer.from([73,68,51,4,0,0,0,0,0,2,1,1]), frame()]);
  const [part] = await indexAAC(data, 180);
  assert.equal(part.start, 12);
  assert.equal(part.end, data.size);
  assert.deepEqual(await indexAAC(data, 180, () => true), []);
});

test("bad input is rejected without producing a partial success", async () => {
  for (const data of [new Blob(), new Blob([frame().subarray(0, 20)]), new Blob([frame(), Buffer.alloc(20)])]) {
    await assert.rejects(indexAAC(data, 60));
  }
  await assert.rejects(indexAAC(new Blob([frame()]), 0));
});
