import { wait, DAY } from "../src/clock.ts";
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { task, offer, bonus, context } from "../src/quests.ts";
import { decode, odds, step } from "../src/game.ts";
import { journey } from "../src/life.ts";
const start = decode(readFileSync("tests/v5.json", "utf8"));
const accepted = task(start, "take"),
  c = accepted.ledger.active;
const arrived = journey(accepted, "port" + c.to);
test("day and cargo change offers, accepted terms persist", () => {
  assert.notDeepEqual(offer(start), offer({ ...start, realm: { cargo: 1 } }));
  assert.deepEqual(decode(JSON.stringify(arrived)).ledger.active, c);
  assert.equal(task(accepted, "deliver"), accepted);
  assert.equal(task(accepted, "take"), accepted);
});
test("delivery is paid once and recorded", () => {
  const g = task(arrived, "deliver", () => 20);
  assert.equal(g.ledger.coins, 6);
  assert.equal(g.ledger.trust[c.to], 1);
  assert.equal(task(g, "sell"), g);
  assert.equal(task(arrived, "deliver", () => 1).ledger.coins, 3);
  assert.equal(JSON.parse(context(g)).recent[0][2], "delivered");
});
test("breach blocks work until reparations", () => {
  const g = journey(task(arrived, "sell"), "port0");
  assert.equal(task(g, "take"), g);
  const h = task(g, "repair");
  assert.equal(h.ledger.coins, 11);
  assert.equal(task(h, "take"), h);
  assert.ok(task(wait(h, DAY), "take").ledger.active);
  assert.equal(task(h, "buy"), h);
  assert.equal(task({ ...h, potions: 0 }, "buy").potions, 1);
});
test("gear affects chance, counter and delivery", () => {
  const g = { ...start, scene: "open", foe: 8 };
  assert.equal(step({ ...g, outfit: 1 }, "strike", () => 1).hp, 10);
  for (const [outfit, a] of [
    [0, "door"],
    [2, "song"],
    [3, "strike"],
  ])
    assert.ok(
      odds({ ...g, outfit }, a).bonus > odds({ ...g, outfit: 1 }, a).bonus,
    );
  assert.equal(bonus({ ...g, outfit: c.kind }, c), 5);
});
test("reject malformed save and protect dead characters", () => {
  assert.throws(() => decode(JSON.stringify({ ...start, notes: [42] })));
  assert.throws(() =>
    decode(
      JSON.stringify({
        ...accepted,
        ledger: { ...accepted.ledger, coins: -1 },
      }),
    ),
  );
  assert.throws(() =>
    decode(
      JSON.stringify({
        ...accepted,
        ledger: { ...accepted.ledger, active: { ...c, to: c.from } },
      }),
    ),
  );
  const dead = journey(journey(start, "port3"), "veil");
  assert.equal(task(dead, "take"), dead);
});

import { start as newHero } from "../src/game.ts";
test("Bram's contract survives a reload and carries into the epilogue", () => {
  const hero = { ...newHero("Iris", 0), unified: true };
  const tavern = journey(hero, "port2");
  const linked = decode(JSON.stringify(task(tavern, "take")));
  const c = linked.ledger.active;
  assert.equal(c.from, 2);
  const delivered = task(journey(linked, "port" + c.to), "deliver", () => 20);
  assert.equal(delivered.ledger.history[0].result, 1);
  const end = ["door", "song", "camp", "rest"].reduce(
    (g, a) => step(g, a, () => 20),
    delivered,
  );
  assert.equal(end.scene, "end");
  assert.equal(end.life.port, c.to);
  assert.equal(decode(JSON.stringify(end)).ledger.history.length, 1);
});
