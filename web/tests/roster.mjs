import { test } from "node:test";
import assert from "node:assert/strict";
import { decode } from "../src/game.ts";
import { journey } from "../src/life.ts";
import { awaken, play, points, names } from "../src/tides.ts";
import { region, ids, art } from "../src/roster.ts";
import { readFileSync } from "node:fs";
const init = decode(readFileSync("tests/v5.json", "utf8"));
test("20 collectible encounters with unique art and first clear rewards", () => {
  const all = [0, 1, 2, 3].flatMap(ids);
  assert.equal(new Set(all.map(art)).size, 20);
  assert.equal(new Set(names[0]).size, 20);
  let g = init;
  for (const i of all) {
    const port = region(i);
    g = journey({ ...g, hp: 12 }, "port" + port);
    assert.equal(awaken(g, (port + 1) % 4), g);
    g = decode(JSON.stringify(awaken(g, i)));
    assert.equal(g.tides.arena.id, i);
    for (let step = 0; step < 25 && g.tides.arena; step++) {
      const a = g.tides.arena;
      const move = a.focus >= 3 ? "song" : a.prev !== "ward" ? "ward" : "spark";
      g = play(g, move, () => 20);
    }
    assert.equal(g.tides.outcome, "win", names[0][i]);
  }
  assert.equal(points(g.tides), 6);
  assert.equal(decode(JSON.stringify(g)).tides.won.length, 20);
  assert.equal(g.ledger.coins, 100);
});
