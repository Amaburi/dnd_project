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
const host = "127.0.0.1:4173",
  root = "http://127.0.0.1:" + port + "/api/v1/campaigns/" + id;
createServer(async (req, res) => {
  const reply = (code, data) => {
    res.writeHead(code, {
      "Content-Type": "application/json",
      "Cache-Control": "no-store",
    });
    res.end(JSON.stringify(data));
  };
  try {
    if (
      req.headers.host !== host ||
      (req.headers.origin && req.headers.origin !== "http://" + host)
    )
      return reply(403, {});
    if (req.url === "/" && req.method === "GET") {
      res.writeHead(200, {
        "Content-Type": "text/html;charset=utf-8",
        "X-Frame-Options": "DENY",
      });
      return res.end(html);
    }
    const headers = {
      Authorization: "Bearer " + token,
      "Content-Type": "application/json",
    };
    let body;
    if (
      req.url === "/actions" &&
      req.method === "POST" &&
      req.headers.origin === "http://" + host &&
      req.headers["content-type"] === "application/json"
    ) {
      let raw = "";
      req.setEncoding("utf8");
      for await (const chunk of req) {
        raw += chunk;
        if (raw.length > 16000) return reply(413, {});
      }
      const { input, character_id, scene } = JSON.parse(raw),
        key = req.headers["idempotency-key"];
      if (
        !/^[a-f0-9-]{36}$/.test(key || "") ||
        ![input, character_id, scene].every((v) => typeof v === "string") ||
        !input.trim() ||
        input.length > 4096 ||
        scene.length > 1024 ||
        !character_id
      )
        return reply(400, {});
      headers["Idempotency-Key"] = key;
      body = JSON.stringify({ input, character_id, scene });
    } else if (
      req.method !== "GET" ||
      !["/characters", "/sessions/active", "/events/recent"].includes(req.url)
    )
      return reply(404, {});
    const r = await fetch(root + req.url, {
      method: req.method,
      headers,
      body,
      redirect: "error",
      signal: AbortSignal.timeout(68000),
    });
    if (!r.ok) return reply(r.status, {});
    const data = await r.json();
    if (req.url === "/characters")
      return reply(
        200,
        (data ?? []).map(({ name, character_id }) => ({ name, character_id })),
      );
    if (req.url === "/sessions/active")
      return reply(200, { title: data.title, id: data.id });
    reply(200, data);
  } catch {
    reply(502, {});
  }
}).listen(4173, "127.0.0.1", () => console.log("http://" + host));
