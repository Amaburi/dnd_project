import { advance, DAY } from "../src/clock.ts";
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { decode } from "../src/game.ts";
import { journey } from "../src/life.ts";
import { campAction, prices } from "../src/camp.ts";
import { awaken, stats, play } from "../src/tides.ts";
import { fresh } from "../src/quests.ts";
const g = {
  ...decode(readFileSync("tests/v5.json", "utf8")),
  ledger: { ...fresh(), coins: 12 },
};
test("market constraints, tent, rest and regional prices", () => {
  assert.equal(campAction(g, "potion"), g);
  const a = campAction(g, "tent");
  assert.equal(a.ledger.coins, 0);
  assert.equal(campAction(a, "food"), a);
  assert.equal(campAction({ ...a, hp: 1 }, "rest").hp, 12);
  assert.equal(prices(journey(g, "port2"))[0], 2);
  const b = campAction(campAction(g, "sellPotion"), "potion");
  assert.equal(b.ledger.coins, 10);
});
test("support consumed once, cannot stack in same season", () => {
  let a = campAction(g, "kael");
  assert.equal(campAction(a, "lyra"), a);
  a = decode(JSON.stringify(awaken(a, 5)));
  assert.equal(stats(a).shield, stats(g).shield + 1);
  assert.equal(campAction(a, "sellFood"), a);
  a = play(a, "flee");
  assert.equal(campAction(a, "lyra"), a);
  const nearby = journey(a, "port1");
  assert.equal(campAction(nearby, "lyra"), nearby);
  assert.equal(
    awaken(campAction(advance(nearby, 92 * DAY), "lyra"), 11).tides.arena.focus,
    4,
  );
});
test("reject invalid camp", () =>
  assert.throws(() => decode(JSON.stringify({ ...g, camp: { food: -1 } }))));

test("one bargain per day, no cross-port discount and no benefit after betrayal", () => {
  const a = campAction(g, "haggle");
  assert.equal(prices(a)[1], 4);
  assert.equal(campAction(a, "haggle"), a);
  assert.equal(prices(journey(a, "port1"))[1], 5);
  assert.equal(prices(advance(a, DAY))[1], 5);
  const bad = campAction(
    { ...g, ledger: { ...g.ledger, trust: [-1, 0, 0, 0] } },
    "haggle",
  );
  assert.equal(prices(bad)[1], 5);
  assert.equal(campAction(bad, "haggle"), bad);
  assert.equal(campAction({ ...g, hp: 0 }, "haggle").hp, 0);
});
