import test from "node:test";
import assert from "node:assert/strict";
import { start, writeSave, read } from "../src/game.ts";
import { pending, matches } from "../src/liveApi.ts";
function storage() {
  const m = new Map();
  return {
    getItem: (k) => m.get(k) ?? null,
    setItem: (k, v) => m.set(k, v),
    removeItem: (k) => m.delete(k),
  };
}
globalThis.localStorage = storage();
globalThis.sessionStorage = storage();
test("linked hero survives recovery and invalid writes", () => {
  const hero = {
    ...start("Iris", 0),
    live: { actor: "a".repeat(24), campaign: "b".repeat(24) },
  };
  writeSave(hero, "auto");
  writeSave({ ...hero, hp: 10 }, "auto");
  assert.throws(() => writeSave({ ...hero, live: {} }, "auto"));
  assert.equal(read("auto").hp, 10);
  localStorage.setItem("ashwoven.9.auto", "{");
  assert.deepEqual(read("auto"), hero);
});
const a = {
  campaign: "c",
  session_id: "s",
  character_id: "p",
  input: "go",
  scene: "",
  key: crypto.randomUUID(),
  tick: 2,
  revision: 3,
  encounter: "none",
};
test("pending action migrates and competing writes cannot replace it", () => {
  sessionStorage.setItem("ashwoven.pending.c", JSON.stringify(a));
  const p = pending("c");
  assert.deepEqual(p.read(), a);
  const b = { ...a, key: crypto.randomUUID() };
  assert.throws(() => p.save(b));
  p.clear(b);
  assert.deepEqual(pending("c").read(), a);
  p.clear(a);
  assert.equal(p.read(), null);
});
test("stale turn and combat versions block retry", () => {
  const w = {
    campaign: "c",
    session: "s",
    actors: [{ id: "p" }],
    world: { tick: 2 },
    revision: 3,
  };
  assert.ok(matches(a, w));
  assert.ok(!matches(a, { ...w, revision: 4 }));
  w.fight = { id: "e", version: 1 };
  assert.ok(!matches(a, w));
  assert.ok(!matches({ ...a, encounter: "e/0" }, w));
  assert.ok(matches({ ...a, encounter: "e/1" }, w));
});
