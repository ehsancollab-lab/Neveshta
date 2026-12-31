const test = require("node:test");
const assert = require("node:assert/strict");
const { setImmediate: nextTurn } = require("node:timers/promises");
const createDictationStream = require("../app/stream.js");

const session = 37;
const insert = (text, more) => ["insert", { session, text, more }];
const cancel = ["cancel", { session }];
const ok = () => new Response(null, { status: 204 });

function fixture() {
  const calls = [];
  let release;
  const first = new Promise(resolve => { release = resolve; });
  const stream = createDictationStream(session, async (method, body) => {
    calls.push([method, { ...body }]);
    return calls.length === 1 ? first : ok();
  });
  return { stream, calls, release };
}

test("finish waits for an outstanding snapshot and finalizes identical text", async () => {
  const { stream, calls, release } = fixture();
  stream.push("صبح زود");
  await nextTurn();
  const result = stream.finish("صبح زود");
  await nextTurn();
  assert.deepEqual(calls, [insert("صبح زود", true)]);
  release(ok());
  assert.equal((await result).status, 204);
  assert.deepEqual(calls, [insert("صبح زود", true), insert("صبح زود", false)]);
});

test("cumulative snapshots serialize, normalize whitespace and skip duplicates", async () => {
  const { stream, calls, release } = fixture();
  stream.push("  صبح\n");
  await nextTurn();
  stream.push("صبح \r\n  زود");
  stream.push("صبح زود");
  await nextTurn();
  assert.deepEqual(calls, [insert("صبح", true)]);
  release(ok());
  await nextTurn();
  stream.push(" صبح\tزود ");
  await nextTurn();
  assert.deepEqual(calls, [insert("صبح", true), insert("صبح زود", true)]);
  const result = await stream.finish("\nصبح  زود\tباران  می‌بارید \n");
  assert.equal(result.status, 204);
  assert.deepEqual(calls, [
    insert("صبح", true),
    insert("صبح زود", true),
    insert("صبح زود باران می‌بارید", false),
  ]);
});

test("a failed insert discards queued work, cancels and preserves the error response", async () => {
  const { stream, calls, release } = fixture();
  stream.push("صبح");
  await nextTurn();
  stream.push("صبح زود");
  const failure = new Response("focus lost", { status: 409 });
  release(failure);
  await nextTurn();
  stream.push("صبح زود باران");
  assert.equal(await stream.finish("صبح زود باران می‌بارید"), failure);
  await nextTurn();
  assert.deepEqual(calls, [insert("صبح", true), cancel]);
});

test("cancel posts immediately and drops pending snapshots even after acknowledgement", async () => {
  const { stream, calls, release } = fixture();
  stream.push("صبح");
  await nextTurn();
  stream.push("صبح زود");
  const result = stream.cancel();
  await nextTurn();
  assert.deepEqual(calls, [insert("صبح", true), cancel]);
  release(ok());
  assert.equal((await result).status, 204);
  await nextTurn();
  assert.deepEqual(calls, [insert("صبح", true), cancel]);
});
