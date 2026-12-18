import { test } from "node:test";
import assert from "node:assert/strict";
import {
  clock,
  now,
  calendar,
  advance,
  travelMinutes,
  DAY,
  wait,
  withLive,
  crossing,
} from "../src/clock.ts";
import { start, decode } from "../src/game.ts";
import { journey } from "../src/life.ts";
const g = { ...start("Iris", 0), unified: true };
test("midnight, leap year, new year and four seasons", () => {
  assert.equal(clock(g).text, "08:00 · 01/03/1248 · Semi");
  const at = (s) =>
    (Date.parse(s + "T00:00:00Z") - Date.UTC(1248, 2, 1)) / 60000;
  for (const [date, serial] of [
    ["1248-03-01", 1],
    ["1248-06-01", 2],
    ["1248-09-01", 3],
    ["1248-12-01", 4],
    ["1249-01-01", 4],
    ["1249-03-01", 5],
    ["1252-02-29", 16],
  ]) {
    const m = at(date);
    assert.equal(calendar(m - 1).time, "23:59");
    assert.equal(calendar(m).time, "00:00");
    assert.equal(calendar(m).serial, serial);
  }
});
test("all route previews match the saved departure season and arrival", () => {
  for (const d of [0, 92, 184, 275])
    for (let from = 0; from < 4; from++)
      for (let to = 0; to < 4; to++) {
        const a = advance({ ...g, trip: { port: from, season: 1 } }, d * DAY);
        const b = journey(a, "port" + to);
        if (from === to) {
          assert.equal(a, b);
          continue;
        }
        assert.equal(now(b) - now(a), travelMinutes(a, to));
        assert.ok(
          crossing(a, to, 0).endsWith(clock(b).time + " " + clock(b).date),
        );
        assert.equal(clock(decode(JSON.stringify(b))).text, clock(b).text);
      }
  assert.equal(travelMinutes(g, 3), 36 * 60);
  assert.equal(travelMinutes(advance(g, 275 * DAY), 3), 54 * 60);
});
test("refresh does not replay a committed server action or erase local time", () => {
  const live = { campaign: "a", state: { elapsed: 60 } };
  const a = wait(withLive(g, live), 480);
  assert.equal(clock(a).time, "17:00");
  assert.equal(now(withLive(a, live)), now(a));
  assert.equal(
    now(withLive(a, { ...live, state: { elapsed: 70 } })),
    now(a) + 10,
  );
  assert.equal(wait({ ...g, hp: 0 }, 60).hp, 0);
  assert.throws(() => decode(JSON.stringify({ ...g, minutes: -1 })));
});
