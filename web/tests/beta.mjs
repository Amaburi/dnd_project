import test from "node:test";
import assert from "node:assert/strict";
import { mkdtemp, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { archive, meter } from "../beta.mjs";
import { snapshot } from "../src/mirror.ts";
import { start, decode } from "../src/game.ts";
const campaign = "a".repeat(24),
  actor = "b".repeat(24);
test("snapshot survives reload and never overwrites offline stats", () => {
  const state = snapshot(
    {
      campaign,
      revision: 4,
      world: { tick: 3, life: { party: ["Lyra"] } },
      actors: [{ id: actor, items: ["Key"], hp: { current: 0, maximum: 22 } }],
    },
    actor,
  );
  const save = { ...start("Iris", 0), live: { actor, campaign, state } };
  const g = decode(JSON.stringify(save));
  assert.equal(g.hp, 12);
  assert.equal(g.live.state.hp, "0/22");
  assert.deepEqual(g.live.state.party, ["Lyra"]);
  state.actor = campaign;
  assert.throws(() => decode(JSON.stringify(save)));
});
test("archive survives restart and refuses stale writes and cross campaign saves", async () => {
  const dir = await mkdtemp(join(tmpdir(), "ash-"));
  try {
    const disk = archive(dir, campaign);
    const save = { ...start("Iris", 0), live: { actor, campaign } };
    const a = await disk.write(save, null);
    assert.deepEqual((await archive(dir, campaign).read()).save, save);
    await assert.rejects(disk.write(save, null), { status: 409 });
    await assert.rejects(
      disk.write({ ...save, live: { actor, campaign: actor } }, a.version),
      { status: 400 },
    );
    assert.equal((await disk.read()).version, a.version);
  } finally {
    await rm(dir, { recursive: true });
  }
});
test("meter counts a recovered response once", () => {
  const m = meter();
  for (let i = 0; i < 3; i++) m.record({ tokens: 121, cost: 0.0004 }, "one");
  m.record({}, "two");
  assert.deepEqual(m.usage, { tokens: 121, usd: 0.0004, reported: 1 });
});
