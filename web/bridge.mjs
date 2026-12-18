import { archive, meter } from "./beta.mjs";
import { homedir } from "node:os";
import { join } from "node:path";
import { gzipSync } from "node:zlib";
import { createServer } from "node:http";
import { readFileSync } from "node:fs";
const {
  DND_API_TOKEN: token,
  ASH_CAMPAIGN: id,
  ASH_PORT: port = "8080",
} = process.env;
if (!/^[a-f0-9]{24}$/i.test(id || "") || !token || !/^\d{1,5}$/.test(port))
  throw Error("Set ASH_CAMPAIGN, DND_API_TOKEN and optional ASH_PORT");
const html = readFileSync(new URL("./dist/index.html", import.meta.url));
const disk = archive(join(homedir(), ".ashwoven", "beta"), id);
const { usage, record } = meter();
let compressed;
const host = "127.0.0.1:4173",
  root = "http://127.0.0.1:" + port + "/api/v1/campaigns/" + id;
const limit = Number(process.env.ASH_MAX_ACTIONS ?? 50);
if (!Number.isSafeInteger(limit) || limit < 1 || token.length < 32)
  throw Error("Invalid action limit or operator token");
let used = 0,
  writing = false;
const fail = (status) => {
  throw Object.assign(Error(), { status });
};
async function api(path, body, key, optional = false) {
  const r = await fetch(root + path, {
    method: body ? "POST" : "GET",
    headers: {
      Authorization: "Bearer " + token,
      "Content-Type": "application/json",
      ...(key ? { "Idempotency-Key": key } : {}),
    },
    body: body ? JSON.stringify(body) : undefined,
    redirect: "error",
    signal: AbortSignal.timeout(body ? 68000 : 8500),
  });
  if (optional && r.status === 404) return null;
  if (!r.ok) fail(r.status);
  return r.json();
}
const optional = (path) => api(path, undefined, undefined, true);
async function world() {
  return { ...(await api("/world")), usage, remaining: limit - used };
}
function outcome(d) {
  return {
    confirmed: d.confirmed,
    fallback: d.fallback,
    speaker: d.npc?.name || d.speaker,
    narration: d.narration || d.event?.narrative?.ai_generated_text,
    warning: d.warning,
    clarification: d.clarification,
    awaiting: d.awaiting_player,
    tokens: d.tokens_used,
    cost: d.cost_usd,
    roll:
      d.check?.roll ||
      d.attack?.roll ||
      d.dice?.roll ||
      d.event?.narrative?.dice_results?.roll,
  };
}
createServer(async (req, res) => {
  const reply = (code, data = {}) => {
    res.writeHead(code, {
      "Content-Type": "application/json",
      "Cache-Control": "no-store",
    });
    res.end(JSON.stringify(data));
  };
  let locked = false;
  try {
    if (
      req.headers.host !== host ||
      (req.headers.origin && req.headers.origin !== "http://" + host)
    )
      fail(403);
    if (req.method === "GET") {
      if (req.url === "/") {
        const gzip = /(^|,)\s*gzip\s*(,|$)/i.test(
          req.headers["accept-encoding"] || "",
        );
        if (gzip && !compressed) compressed = gzipSync(html, { level: 1 });
        res.writeHead(200, {
          Vary: "Accept-Encoding",
          ...(gzip ? { "Content-Encoding": "gzip" } : {}),
          "Content-Type": "text/html;charset=utf-8",
          "X-Frame-Options": "DENY",
          "Cache-Control": "no-store",
        });
        return res.end(gzip ? compressed : html);
      }
      if (req.url === "/world") return reply(200, await world());
      fail(404);
    }
    if (
      req.method !== "POST" ||
      req.headers.origin !== "http://" + host ||
      req.headers["content-type"] !== "application/json"
    )
      fail(403);
    const path = req.url;
    if (
      ![
        "/archive",
        "/restore",
        "/start",
        "/hero",
        "/advance",
        "/initiative",
        "/monster",
        "/companion",
        "/actions",
        "/actions/status",
      ].includes(path)
    )
      fail(404);
    let raw = "";
    req.setEncoding("utf8");
    for await (const part of req) {
      raw += part;
      if (raw.length > (path === "/archive" ? 1500000 : 18000)) fail(413);
    }
    let b;
    try {
      b = JSON.parse(raw);
    } catch {
      fail(400);
    }
    if (b?.campaign !== id) fail(409);
    if (path !== "/actions/status") {
      if (writing) fail(409);
      writing = locked = true;
    }
    if (path === "/restore") return reply(200, await disk.read());
    if (path === "/archive") {
      const w = await world();
      if (!w.actors.some((a) => a.id === b.save?.live?.actor)) fail(409);
      return reply(200, await disk.write(b.save, b.version));
    }
    if (path === "/hero") {
      const { name, race, variant, background } = b;
      if (
        ![name, race, variant, background, b.class].every(
          (v) => typeof v === "string" && v.length <= 40,
        )
      )
        fail(400);
      if (await optional("/encounters/active")) fail(409);
      return reply(
        200,
        await api("/heroes", {
          name,
          race,
          variant,
          background,
          class: b.class,
        }),
      );
    }
    if (path === "/start") {
      if (await optional("/sessions/active")) fail(409);
      const places = await api("/locations");
      const shore = places?.find((p) => p.location_id === "ashwoven-shore");
      const s = await api("/sessions", {
        title: "Ashwoven",
        ...(shore ? { location: { current_location: shore.location_id } } : {}),
      });
      await api("/sessions/" + s.id + "/start", {});
      return reply(200);
    }
    const {
      input,
      character_id,
      scene,
      session_id,
      tick,
      revision,
      encounter,
    } = b;
    if (typeof session_id !== "string" || !session_id) fail(400);
    if (["/monster", "/companion", "/advance", "/initiative"].includes(path)) {
      if (!/^[a-f0-9]{24}$/.test(b.id) || typeof b.id !== "string") fail(400);
      const active = await api("/sessions/active"),
        fight = await api("/encounters/active");
      if (
        active.session_id !== session_id ||
        fight.id !== b.id ||
        (b.version !== undefined && (fight.version ?? 0) !== b.version) ||
        fight.combat_state.round !== b.round ||
        fight.combat_state.turn !== b.turn
      )
        fail(409);
      const init = fight.combat_state.phase === "not_started";
      const monster = fight.combatants?.[b.turn]?.source_type === "monster";
      const ally = fight.combatants?.[b.turn]?.source_type === "companion";
      if (
        path !==
        (init
          ? "/initiative"
          : ally
            ? "/companion"
            : monster
              ? "/monster"
              : "/advance")
      )
        fail(409);
      if (path !== "/monster" && !ally) {
        await api(
          "/encounters/" + b.id + (init ? "/initiative" : "/next-turn"),
          {},
        );
        return reply(200);
      }
      if (used >= limit) fail(429);
      used++;
      return reply(200, {
        ...record(
          outcome(await api("/encounters/" + b.id + "/resolve-turn", {})),
          [b.id, b.round, b.turn].join("/"),
        ),
        ...(ally ? { speaker: fight.combatants[b.turn].name } : {}),
      });
    }
    const key = req.headers["idempotency-key"];
    if (
      !/^[a-f0-9-]{36}$/.test(key || "") ||
      (tick !== undefined && (!Number.isSafeInteger(tick) || tick < 0)) ||
      (revision !== undefined &&
        (!Number.isSafeInteger(revision) || revision < 0)) ||
      (encounter !== undefined &&
        (typeof encounter !== "string" ||
          !/^(none|[a-f0-9]{24}\/\d+)$/.test(encounter))) ||
      ![input, character_id, scene].every((v) => typeof v === "string") ||
      !input.trim() ||
      input.length > 4096 ||
      scene.length > 1024 ||
      !character_id
    )
      fail(400);
    if (path === "/actions") {
      if (used >= limit) fail(429);
      used++;
    }
    return reply(
      200,
      record(
        outcome(
          await api(
            path,
            {
              input,
              character_id,
              scene,
              session_id,
              tick,
              revision,
              encounter,
            },
            key,
          ),
        ),
        key,
      ),
    );
  } catch (e) {
    reply(e.status || 502);
  } finally {
    if (locked) writing = false;
  }
}).listen(4173, "127.0.0.1", () => console.log("http://" + host));
