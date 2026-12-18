import { advance, DAY } from "../src/clock.ts";
import test from "node:test";
import assert from "node:assert/strict";
import { step, start, parse, read } from "../src/game.ts";
const first = start("Nara", 0);
test("reject invalid and ambiguous commands without rolling", () => {
  assert.equal(
    step(first, "song", () => assert.fail()),
    first,
  );
  assert.equal(parse(first, "periksa kunci atau buka pintu"), undefined);
  assert.equal(parse(first, "tanya Lyra"), "hint");
});
test("same roll with and without clue", () => {
  assert.equal(step(first, "door", () => 4).scene, "forced");
  assert.equal(step(step(first, "hint"), "door", () => 4).scene, "open");
});
test("pacify and rest", () => {
  const final = ["door", "song", "camp", "talk", "rest"].reduce(
    (s, a) => step(s, a, () => 20),
    first,
  );
  assert.equal(final.scene, "end");
  assert.equal(final.hp, 12);
});
test("defeat and recover", () => {
  const result = ["door", "strike", "strike", "strike", "strike"].reduce(
    (s, a) => step(s, a, () => 1),
    first,
  );
  assert.equal(result.scene, "escape");
  assert.deepEqual(step(result, "rest").foe, 8);
});
test("save and reload", () => {
  globalThis.localStorage = { getItem: () => JSON.stringify(first) };
  assert.deepEqual(read("auto"), first);
  globalThis.localStorage.getItem = () => "{}";
  assert.throws(() => read("auto"));
});
import {
  classes,
  races,
  decode,
  heal,
  variants,
  talent,
  specialty,
} from "../src/game.ts";
test("168 preset combinations", () => {
  assert.equal(classes.length, 12);
  assert.equal(races.length, 14);
  for (const [role] of classes.entries())
    for (const race of races) {
      const g = {
        ...start("Mira", role),
        race,
        variant: variants(race)[0] ?? "",
      };
      assert.deepEqual(decode(JSON.stringify(g)), g);
      assert.ok(talent(role));
      assert.ok([0, 1, 2].includes(specialty[role]));
    }
});
test("v1 migrates, invalid roll rejected", () => {
  const { race, variant, background, potions, ...old } = first;
  assert.deepEqual(decode(JSON.stringify(old)), first);
  assert.throws(() =>
    decode(JSON.stringify({ ...old, history: [{ scene: "shore", roll: 99 }] })),
  );
});
test("potions cannot exceed HP or revive a fallen hero", () => {
  assert.equal(heal(first), first);
  const g = heal({ ...first, hp: 9 });
  assert.equal(g.hp, 12);
  assert.equal(g.potions, 1);
  assert.equal(heal({ ...first, hp: 0 }).potions, 2);
});
import { odds } from "../src/game.ts";
test("Lyra improves both checks", () => {
  for (const a of ["door", "song"])
    assert.equal(
      odds({ ...first, heard: true }, a).chance -
        odds({ ...first, heard: false }, a).chance,
      a === "door" ? 15 : 30,
    );
});
test("legacy save works, incomplete custom set rejected", () => {
  assert.equal(decode(JSON.stringify(first)).name, first.name);
  assert.throws(() =>
    decode(JSON.stringify({ ...first, mode: "custom", faces: [] })),
  );
});
import { journey } from "../src/life.ts";
const end = ["door", "song", "camp", "rest"].reduce(
  (g, a) => step(g, a, () => 20),
  first,
);
for (const [id, port] of [
  ["kael", "port1"],
  ["lyra", "port2"],
]) {
  test(id + " family", () => {
    const couple = [id, port, id, "port0", id, "port1", id, "child"].reduce(
      journey,
      end,
    );
    assert.equal(couple.life.family, 1);
    assert.equal(journey(couple, "adopt").life.family, 4);
    const early = ["begin", "port3", "port2"].reduce(journey, couple);
    assert.equal(early.life.family, 2);
    const later = advance(early, 90 * DAY);
    assert.equal(later.life.family, 3);
    const born = advance(decode(JSON.stringify(later)), 180 * DAY);
    assert.equal(decode(JSON.stringify(born)).life.family, 4);
  });
}
test("permanent and recoverable death", () => {
  const dead = ["port3", "veil"].reduce(journey, end);
  assert.equal(dead.hp, 0);
  assert.equal(journey(dead, "ritual").hp, 6);
  const gone = decode(JSON.stringify(journey(dead, "sever")));
  for (const action of ["ritual", "port0", "kael"])
    assert.equal(journey(gone, action), gone);
  assert.equal(heal(gone), gone);
});
import { decree, faceFor } from "../src/realm.ts";
test("14 distinct pairs and Nara", () => {
  assert.equal(races.length, 14);
  assert.equal(faceFor(races.indexOf("Human"), "f"), "nara");
  races.forEach((_, i) => assert.notEqual(faceFor(i, "f"), faceFor(i, "m")));
});
for (const v of [1, 2])
  test("court route " + v, () => {
    assert.equal(decree(end, "rule", 1), end);
    const cargo = decree(journey(end, "port2"), "cargo", v);
    const oath = decree(journey(cargo, "port3"), "pact", v);
    assert.equal(journey(journey(oath, "veil"), "ritual").hp, v === 1 ? 4 : 8);
    const court = journey(oath, "port1");
    assert.equal(decree(court, "rule", 3 - v), court);
    const won = decree(court, "rule", v);
    assert.equal(decode(JSON.stringify(won)).realm.rule, v);
    assert.throws(() => decode(JSON.stringify({ ...won, sex: "invalid" })));
  });
