import { test } from "node:test";
import assert from "node:assert/strict";
import { installCouncil } from "../council.mjs";
test("migrate a legacy roster twice without replacing Lyra", async () => {
  const existing = [{ name: "Lyra", role: "Penjaga peta", memories: ["old"] }];
  const create = async (path, n) => {
    assert.equal(path, "/abc/npcs");
    existing.push(n);
  };
  for (let i = 0; i < 2; i++) await installCouncil("abc", create, existing);
  assert.equal(existing.length, 3);
  assert.deepEqual(existing[0].memories, ["old"]);
});
test("name collision fails before a partial migration", async () => {
  let writes = 0;
  await assert.rejects(
    installCouncil("abc", async () => writes++, [{ name: "mira" }]),
  );
  assert.equal(writes, 0);
});
