import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { decode, start } from "../src/game.ts";
import { awaken, intent, play, train, stats, points } from "../src/tides.ts";
import { journey } from "../src/life.ts";
const g = decode(readFileSync("tests/v5.json", "utf8"));
const battle = awaken(g);
test("gate and focus", () => {
  const intro = start("Nara", 0);
  assert.equal(awaken(intro), intro);
  assert.equal(play(battle, "mend"), battle);
  const s = play(battle, "song");
  assert.equal(s.tides.arena.focus, 0);
  assert.equal(play(s, "song"), s);
  const w = play(s, "ward");
  assert.equal(play(w, "ward"), w);
  assert.equal(w.hp, s.hp);
  assert.deepEqual(decode(JSON.stringify(w)), JSON.parse(JSON.stringify(w)));
});
test("single reward per creature, spend once", () => {
  const win = play(play(battle, "song"), "spark", () => 20);
  assert.equal(win.tides.outcome, "win");
  assert.equal(points(win.tides), 1);
  const trained = train(win, 2);
  assert.equal(stats(trained).wave, 6);
  assert.equal(train(trained, 0), trained);
  const again = play(play(awaken(trained), "song"), "spark", () => 20);
  assert.equal(points(again.tides), 0);
});
test("adaptive intents", () => {
  for (const [id, hp, kind] of [
    [0, 10, 1],
    [1, 16, 2],
    [2, 18, 3],
    [3, 10, 4],
  ]) {
    const a = { round: id ? 2 : 3, id, hp, focus: 3 };
    assert.equal(intent(a).kind, kind);
    assert.equal(intent({ ...a, prev: "ward" }).kind, 0);
  }
  const oct = awaken(journey(g, "port2"));
  assert.equal(play(oct, "ward").tides.arena.focus, 5);
  assert.equal(play(oct, "spark", () => 1).tides.arena.focus, 2);
  const stag = awaken(journey(g, "port3"));
  stag.tides.arena = { ...stag.tides.arena, hp: 10, round: 2 };
  assert.equal(play(stag, "wave").tides.last.regen, 0);
  assert.equal(play(stag, "spark", () => 1).tides.last.regen, 3);
});
test("defeat, retreat, save validation", () => {
  const defeat = play({ ...battle, hp: 1 }, "spark", () => 1);
  assert.equal(defeat.hp, 6);
  assert.equal(defeat.tides.outcome, "loss");
  assert.equal(play(battle, "flee").tides.arena, undefined);
  for (const patch of [
    { skills: [2, 2, 2] },
    { won: [1, 1] },
    { arena: { ...battle.tides.arena, id: 2 } },
    { arena: null },
  ]) {
    assert.throws(() =>
      decode(
        JSON.stringify({ ...battle, tides: { ...battle.tides, ...patch } }),
      ),
    );
  }
});
test("all trials beatable without mastery", () => {
  for (let id = 0; id < 4; id++) {
    let s = awaken(journey(g, "port" + id));
    for (let i = 0; i < 8 && s.tides.arena; i++) s = play(s, "spark", () => 20);
    assert.equal(s.tides.outcome, "win");
  }
});
