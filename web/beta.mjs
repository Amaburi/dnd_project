import { mkdir, readFile, rename, writeFile, rm } from "node:fs/promises";
import { randomUUID, createHash } from "node:crypto";
import { join } from "node:path";
export function archive(dir, id) {
  if (!/^[a-f0-9]{24}$/i.test(id)) throw Error("campaign");
  const file = join(dir, id + ".json");
  async function read() {
    let raw;
    try {
      raw = await readFile(file, "utf8");
    } catch (e) {
      if (e.code === "ENOENT") return { version: null };
      throw e;
    }
    const data = JSON.parse(raw);
    if (data.save?.live?.campaign !== id) throw Error("archive");
    return { ...data, version: createHash("sha256").update(raw).digest("hex") };
  }
  async function write(save, version) {
    if (
      save?.live?.campaign !== id ||
      !Array.isArray(save?.history) ||
      typeof save?.name !== "string" ||
      !/^[a-f0-9]{24}$/.test(save.live.actor)
    )
      throw Object.assign(Error(), { status: 400 });
    if ((await read()).version !== version)
      throw Object.assign(Error(), { status: 409 });
    await mkdir(dir, { recursive: true, mode: 0o700 });
    const tmp = file + "." + randomUUID();
    try {
      await writeFile(
        tmp,
        JSON.stringify({ save, date: new Date().toISOString() }),
        { flag: "wx", mode: 0o600 },
      );
      await rename(tmp, file);
    } finally {
      await rm(tmp, { force: true });
    }
    return read();
  }
  return { read, write };
}
export function meter() {
  const seen = new Set();
  const usage = { tokens: 0, usd: 0, reported: 0 };
  function record(result, key) {
    if (
      !seen.has(key) &&
      (Number.isFinite(result.tokens) || Number.isFinite(result.cost))
    ) {
      seen.add(key);
      usage.tokens += Math.max(0, Number(result.tokens) || 0);
      usage.usd += Math.max(0, Number(result.cost) || 0);
      usage.reported++;
    }
    return result;
  }
  return { usage, record };
}
