import test from "node:test";
import assert from "node:assert/strict";
import { portraitCell } from "../src/portraits.ts";
test("every preset maps to eight unique cells, preserving Nara", () => {
  const seen = new Set();
  for (let race = 0; race < 14; race++)
    for (const sex of ["f", "m"])
      for (let m = 0; m < 8; m++) {
        const cell = portraitCell(race, sex, m);
        if (race === 3 && sex === "f") {
          assert.equal(cell, null);
          continue;
        }
        assert.ok(cell.row < cell.rows && cell.col < 4 && cell.sheet >= 0);
        seen.add(JSON.stringify(cell));
      }
  assert.equal(seen.size, 216);
});
