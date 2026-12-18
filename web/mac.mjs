// Run from a trusted checkout. Secrets stay outside the repository.
import { spawn, spawnSync } from "node:child_process";
import { randomBytes } from "node:crypto";
import { mkdirSync, existsSync, readFileSync, writeFileSync } from "node:fs";
import { homedir } from "node:os";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { setTimeout as delay } from "node:timers/promises";
import { parseEnv } from "node:util";
const root = fileURLToPath(new URL("../", import.meta.url)),
  web = join(root, "web");
const home = join(homedir(), ".ashwoven"),
  file = join(home, "beta.env"),
  idFile = join(home, "campaign.id");
const mode = process.argv[2] ?? "play";
function stop(msg) {
  throw Error(msg);
}
function run(command, args, cwd = root, env = process.env) {
  const r = spawnSync(command, args, { cwd, env, stdio: "inherit" });
  if (r.error) stop("Gagal menjalankan " + command);
  if (r.status !== 0) process.exit(r.status ?? 1);
}
if (Number(process.versions.node.split(".")[0]) < 24) stop("Gunakan Node 24");
mkdirSync(home, { recursive: true, mode: 0o700 });
if (mode === "install") {
  run("go", ["version"]);
  run("npm", ["ci"], web);
  run("npm", ["test"], web);
  run("npm", ["run", "build"], web);
  run("go", [
    "build",
    "-buildvcs=false",
    "-o",
    join(home, "server"),
    "./cmd/server",
  ]);
  if (!existsSync(file))
    writeFileSync(
      file,
      "MONGODB_URI=\nMONGODB_DATABASE=ashwoven_beta_120\nAI_MODEL=openai/gpt-oss-120b\nGROQ_API_KEY=\nDND_API_TOKEN=" +
        randomBytes(32).toString("hex") +
        "\n",
      { flag: "wx", mode: 0o600 },
    );
  console.log("Isi MONGODB_URI dan GROQ_API_KEY di " + file);
  process.exit(0);
}
if (!existsSync(file)) stop("Jalankan node web/mac.mjs install");
const { DND_API_TOKEN, MONGODB_URI, GROQ_API_KEY, AI_MODEL, MONGODB_DATABASE } =
  parseEnv(readFileSync(file, "utf8"));
const model = AI_MODEL || process.env.AI_MODEL || "openai/gpt-oss-120b";
const database = MONGODB_DATABASE || process.env.MONGODB_DATABASE;
console.log("Groq · " + model);
if (mode === "provider") {
  if (!GROQ_API_KEY) stop("Isi GROQ_API_KEY");
  run("go", ["run", "./cmd/provider-check", "-live", "-model", model], root, {
    ...process.env,
    GROQ_API_KEY,
  });
  process.exit(0);
}
if (
  !["new", "play"].includes(mode) ||
  !MONGODB_URI ||
  !GROQ_API_KEY ||
  DND_API_TOKEN?.length < 32 ||
  !DND_API_TOKEN
)
  stop("Periksa beta.env dan pilihan new atau play");
if (mode === "new" && existsSync(idFile))
  stop("Campaign sudah ada. Gunakan play.");
if (mode === "play" && !existsSync(idFile))
  stop("Buat campaign dengan new terlebih dahulu");
const rates =
  model === "openai/gpt-oss-20b"
    ? ["0.17", "0.36"]
    : model === "openai/gpt-oss-120b"
      ? ["0.33", "0.71"]
      : ["0", "0"];
const shared = {
  ...process.env,
  DND_API_TOKEN,
  AI_MODEL: model,
  AI_PRICING_PROMPT_USD_PER_MILLION: rates[0],
  AI_PRICING_COMPLETION_USD_PER_MILLION: rates[1],
  ...(database ? { MONGODB_DATABASE: database } : {}),
  ASH_PORT: "8080",
  APP_HOST: "127.0.0.1",
  APP_PORT: "8080",
};
const server = spawn(join(home, "server"), [], {
  cwd: root,
  env: { ...shared, MONGODB_URI, GROQ_API_KEY },
  stdio: "inherit",
});
let ended = false,
  bridge;
server.on("exit", () => {
  ended = true;
  bridge?.kill();
});
server.on("error", () => {
  ended = true;
});
for (const sig of ["SIGINT", "SIGTERM"])
  process.on(sig, () => {
    ended = true;
    bridge?.kill();
    server.kill();
  });
try {
  let ready = false;
  for (let i = 0; i < 60 && !ended; i++) {
    await delay(500);
    try {
      const r = await fetch("http://127.0.0.1:8080/health", {
        signal: AbortSignal.timeout(800),
        redirect: "error",
      });
      if (r.ok && (await r.json()).status === "healthy") {
        ready = true;
        break;
      }
    } catch {}
  }
  if (!ready || ended)
    stop("Backend belum siap. Periksa MongoDB dan port 8080.");
  if (mode === "new") {
    const result = spawnSync(process.execPath, ["start-campaign.mjs"], {
      cwd: web,
      env: shared,
      encoding: "utf8",
    });
    const id = result.stdout?.match(/^ASH_CAMPAIGN=([a-f0-9]{24})$/m)?.[1];
    if (id) writeFileSync(idFile, id, { flag: "wx", mode: 0o600 });
    if (!id || result.status !== 0)
      stop("Setup belum lengkap. Periksa campaign sebelum mengulang.");
  }
  const ASH_CAMPAIGN = readFileSync(idFile, "utf8").trim();
  if (!/^[a-f0-9]{24}$/.test(ASH_CAMPAIGN)) stop("ID campaign tidak valid");
  bridge = spawn(process.execPath, ["bridge.mjs"], {
    cwd: web,
    env: { ...shared, ASH_CAMPAIGN },
    stdio: "inherit",
  });
  await new Promise((resolve, reject) => {
    bridge.on("error", reject);
    bridge.on("exit", (code) =>
      code ? reject(Error("Bridge gagal")) : resolve(),
    );
  });
} finally {
  server.kill();
}
