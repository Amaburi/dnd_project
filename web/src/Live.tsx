import { ports } from "./Story";
import { clock, withLive } from "./clock.ts";
import { locals, parcels } from "./quests";
import { portrait } from "./Character";
import { snapshot } from "./mirror";
import { decode, classes, type Game } from "./game";
import { Cast, Speaker, Chat } from "./Cast";
import { WorldLedger } from "./WorldLedger";
import { useEffect, useRef, useState } from "react";
import { Die } from "./Die";
import {
  pending,
  matches,
  stamp as encounterStamp,
  request,
  type Action,
  type Outcome,
  type World,
} from "./liveApi";
export function Live({
  embedded,
  explore,
  lockMap,
  fallback,
  l,
  summary,
  hero,
  restore,
  bind,
  pin,
}: {
  l: number;
  embedded: boolean;
  explore: () => void;
  lockMap: (v: boolean) => void;
  fallback: (input: string) => void;
  hero?: Game;
  restore: (g: Game) => void;
  bind?: (v: NonNullable<Game["live"]>) => boolean;
  summary?: string;
  pin?: (line: string) => void;
}) {
  const t = (id: string, en: string) => (l ? en : id);
  const [world, W] = useState<World>(),
    [id, I] = useState(""),
    [draft, D] = useState(""),
    [scene, S] = useState(""),
    [problem, P] = useState(""),
    [answer, R] = useState<Outcome>(),
    [saved, mark] = useState(false),
    [busy, B] = useState(false),
    [job, J] = useState<Action | null>(null);
  type Archive = { version: string | null; save?: Game; date?: string };
  const [backup, setBackup] = useState<Archive>();
  const lock = useRef(false);
  const local = location.origin === "http://127.0.0.1:4173";
  const actor = world?.actors.find((a) => a.id === id);
  const [said, Said] = useState("");
  const [inherited, Inherited] = useState<string[]>([]);
  const valid =
    !!actor &&
    !!world?.session &&
    (!job || (matches(job, world) && job.character_id === id));
  const line = [
    answer?.clarification ||
      answer?.narration ||
      (answer?.awaiting ? t("Giliran pemain", "Player turn") : ""),
    answer?.warning,
  ]
    .filter(Boolean)
    .join(" · ");
  const roll = answer?.roll;
  function complete(a: Action, r: Outcome) {
    pending(a.campaign).clear(a);
    J(null);
    Said(a.input);
    R(r);
    mark(false);
    D(r.clarification ? a.input : "");
    P("");
  }
  async function sync(check = true, linked = hero?.live) {
    let w = await request<World>("/world");
    const waiting = pending(w.campaign).read();
    if (
      embedded &&
      ((waiting && waiting.character_id !== linked?.actor) ||
        (linked && linked.campaign !== w.campaign))
    )
      throw 409;
    if (embedded && hero && !waiting) {
      if (!linked) {
        if (w.fight) throw 409;
        if (w.world.life?.party?.length) Inherited(w.world.life.party);
        const r = await request<{ id: string }>("/hero", {
          campaign: w.campaign,
          name: hero.name,
          race: hero.race,
          variant: hero.variant,
          background: hero.background,
          class: classes[hero.role],
        });
        linked = { actor: r.id, campaign: w.campaign };
        w = await request<World>("/world");
      }
      if (!w.actors.some((a) => a.id === linked?.actor)) throw 409;
      if (!w.session) {
        await request("/start", { campaign: w.campaign });
        w = await request<World>("/world");
      }
    }
    W(w);
    if (
      bind &&
      linked?.campaign === w.campaign &&
      w.actors.some((a) => a.id === linked.actor)
    ) {
      const state = snapshot(w, linked.actor);
      if (
        JSON.stringify(state) !== JSON.stringify(linked.state) &&
        !bind({ ...linked, state })
      )
        P(t("Save lokal gagal.", "Local save failed."));
    }

    const a = pending(w.campaign).read();
    I(
      (old) =>
        a?.character_id ||
        (embedded && linked?.actor) ||
        (w.actors.some((v) => v.id === old)
          ? old
          : hero?.live
            ? hero.live.campaign === w.campaign
              ? hero.live.actor
              : ""
            : w.actors[0]?.id || ""),
    );
    J(a);
    if (!a) return;
    D(a.input);
    S(a.scene);
    if (check) {
      const r = await request<Outcome>("/actions/status", a, a.key);
      if (r.confirmed) {
        complete(a, r);
        return;
      }
      P(
        !matches(a, w)
          ? t(
              "Sesi atau giliran berubah. Aksi lama diblokir.",
              "Session or turn changed. Previous action blocked.",
            )
          : t(
              "Belum ada konfirmasi. Cek riwayat sebelum mencoba lagi.",
              "Unconfirmed. Check history before retrying.",
            ),
      );
    }
  }
  async function run(f: () => Promise<void>) {
    if (lock.current) return;
    lock.current = true;
    B(true);
    P("");
    try {
      await f();
    } catch (e) {
      P(
        e === 401 || e === 403
          ? t("Periksa akses bridge.", "Check bridge access.")
          : e === 429
            ? t("Batas permintaan tercapai.", "Request limit reached.")
            : e === 409
              ? t(
                  "Status berubah. Cek riwayat.",
                  "State changed. Refresh history.",
                )
              : t(
                  "Gagal sinkronisasi. Cek server, penyimpanan tab dan riwayat.",
                  "Sync failed. Check server, tab storage and history.",
                ),
      );
    } finally {
      lock.current = false;
      B(false);
    }
  }
  useEffect(() => {
    if (local)
      void run(async () => {
        try {
          await sync();
        } catch (e) {
          if (
            embedded &&
            (e instanceof TypeError || e === 502 || e === 503) &&
            !hero?.live
          ) {
            fallback("");
            return;
          }
          throw e;
        }
      });
  }, []);
  async function safeSend() {
    if (!navigator.locks || !world) return send();
    await navigator.locks.request(
      "ashwoven.action." + world.campaign,
      { ifAvailable: true },
      async (lock) => {
        if (!lock) {
          P(
            t(
              "Tab lain sedang mengirim aksi.",
              "Another tab is sending an action.",
            ),
          );
          return;
        }
        await send();
      },
    );
  }
  async function send() {
    if (!valid || !world?.session || !draft.trim()) return;
    if (embedded && !job && !world.fight && !world.remaining) {
      fallback(draft.trim());
      return;
    }
    const a = job || {
      tick: world.world.tick,
      revision: world.revision,
      encounter: encounterStamp(world),
      campaign: world.campaign,
      session_id: world.session,
      character_id: id,
      input: draft.trim(),
      scene:
        embedded && !scene && hero?.live?.actor === id
          ? JSON.stringify({
              time: clock(hero, 1).text,
              scene: hero.scene,
              hero: hero.name,
              background: hero.background,
              role: classes[hero.role],
              race: hero.race,
              hook: "Tide Tower. A forgotten child left a key. Lyra and Kael are acquaintances unless recruited.",
              delivery: hero.ledger?.active && {
                from: locals[hero.ledger.active.from],
                to: locals[hero.ledger.active.to],
                item: parcels[l][hero.ledger.active.kind],
              },
              port: ports(l)[hero.trip?.port ?? hero.life?.port ?? 0],
            })
          : scene,
      key: crypto.randomUUID(),
    };
    const store = pending(a.campaign);
    if (!job && store.read()) {
      await sync();
      return;
    }
    store.save(a);
    J(a);
    R(undefined);
    let result: Outcome;
    try {
      result = await request<Outcome>("/actions", a, a.key);
    } catch (e) {
      if (
        e === 400 ||
        e === 401 ||
        e === 403 ||
        e === 404 ||
        e === 413 ||
        e === 429
      ) {
        if (!job) {
          store.clear(a);
          J(null);
        }
        if (e === 400 || e === 404 || e === 413) {
          P(
            t(
              "Aksi ditolak. Periksa input dan sesi.",
              "Action rejected. Check input and session.",
            ),
          );
          return;
        }
        throw e;
      }
      await sync();
      return;
    }
    if (embedded && result.fallback && !world.fight) {
      store.clear(a);
      J(null);
      fallback(a.input);
      return;
    }
    complete(a, result);
    await sync(false);
  }
  const fight = world?.fight;
  useEffect(() => {
    if (embedded) {
      lockMap(!world || busy || !!job || !!fight);
      return () => lockMap(false);
    }
  }, [embedded, world, busy, job, fight, lockMap]);
  function prepareCombat(input: string) {
    D(input);
    document.getElementById("live-action")?.focus();
  }
  const canDraft = valid && !busy && !job && !draft.trim();
  const turnPath =
    fight?.phase === "not_started"
      ? "/initiative"
      : fight?.companion
        ? "/companion"
        : fight?.monster
          ? "/monster"
          : "/advance";
  const [automatic, auto] = useState(true);
  const stamp = fight && [fight.id, fight.round, fight.turn].join("/");
  const attempted = useRef("");
  function resolveTurn() {
    if (!fight || !world || !stamp || lock.current) return;
    attempted.current = stamp;
    void run(async () => {
      R(undefined);
      mark(false);
      try {
        R(
          await request<Outcome>(turnPath, {
            ...fight,
            campaign: world.campaign,
            session_id: world.session,
          }),
        );
      } finally {
        await sync();
      }
    });
  }
  useEffect(() => {
    if (
      !automatic ||
      !fight?.companion ||
      !world?.remaining ||
      job ||
      busy ||
      problem ||
      attempted.current === stamp
    )
      return;
    const timer = window.setTimeout(resolveTurn, 1300);
    return () => clearTimeout(timer);
  }, [automatic, stamp, world, busy, job, problem]);
  if (!local)
    return (
      <>
        {" "}
        <Cast l={l} />
        <p>
          {t(
            "Jalankan npm run live sesuai README lalu buka",
            "Run npm run live as described in README, then open",
          )}{" "}
          http://127.0.0.1:4173
        </p>
      </>
    );
  return (
    <section className="online">
      {embedded && hero && (
        <>
          <div className="voice">
            {portrait(0, 0, hero)}
            <p>
              <b>
                {hero.name} · {classes[hero.role]}
              </b>
              {actor?.hp && "HP " + actor.hp.current + "/" + actor.hp.maximum} ·{" "}
              {hero.trip || hero.life
                ? ports(l)[hero.trip?.port ?? hero.life?.port ?? 0]
                : world?.scene || t("Menara Pasang", "Tide Tower")}
            </p>
          </div>
          {inherited.length > 0 && (
            <p>
              {t(
                "Di pelabuhan kau bertemu rombongan yang sudah terbentuk di campaign ini.",
                "At the docks you meet the party already travelling in this campaign.",
              )}{" "}
              {inherited.join(", ")}.
            </p>
          )}
          {hero.ledger?.active && (
            <p>
              {t("Titipan", "Delivery")} · {parcels[l][hero.ledger.active.kind]}{" "}
              → {locals[hero.ledger.active.to]}
            </p>
          )}
          {!answer && !world?.history && (
            <article>
              {t(
                "Air surut. Di balik pintu menara, anak itu mengetuk lagi. Lyra sedang menambatkan perahu. Apa yang kau lakukan?",
                "The tide recedes. The child knocks again behind the tower door. Lyra is tying up her boat. What do you do?",
              )}
            </article>
          )}
          {!answer && world?.history && (
            <article>{world.history.slice(-480)}</article>
          )}
          {!fight && !job && world && (
            <button disabled={busy} onClick={explore}>
              {t("Jelajah · Kedai & tugas", "Explore · Tavern & jobs")}
            </button>
          )}
          {!fight && !job && (
            <button disabled={busy} onClick={() => fallback("")}>
              {t("Jelajahi kisah lokal", "Explore local story")}
            </button>
          )}
          {problem && <p role="alert">{problem}</p>}
          {busy && <small>{t("Menunggu…", "Waiting…")}</small>}
        </>
      )}
      <details className="utilities" open={embedded ? undefined : true}>
        <summary>
          {t("Rombongan, peta & catatan", "Party, map & records")}
        </summary>
        <strong>
          {world?.title} {world?.subtitle && " · " + world.subtitle}
        </strong>
        <small>
          {t(
            "Status sesi AI dicatat di save terhubung. Aksi memakai kuota AI.",
            "Linked saves record AI session status. Actions use AI credits.",
          )}{" "}
          {world && t("Sisa permintaan ", "Requests left ") + world.remaining}
        </small>
        <button disabled={busy} onClick={() => run(() => sync())}>
          {t("Cek riwayat", "Refresh history")}
        </button>
        {world && (
          <details className="betaArchive">
            <summary>
              {t("Cadangan & biaya sesi", "Backup & session cost")}
            </summary>
            {world.usage && (
              <p>
                {world.usage.reported} × · {world.usage.tokens} token · ≈ US$
                {world.usage.usd.toFixed(5)}{" "}
                {t(
                  "(respons tercatat sejak bridge aktif)",
                  "(reported responses since bridge start)",
                )}
              </p>
            )}
            <button
              disabled={busy || !!job}
              onClick={() =>
                run(async () =>
                  setBackup(
                    await request<Archive>("/restore", {
                      campaign: world.campaign,
                    }),
                  ),
                )
              }
            >
              {t("Periksa cadangan komputer", "Check computer backup")}
            </button>
            {backup && (
              <>
                <p>
                  {backup.date
                    ? backup.save?.name +
                      " · " +
                      new Date(backup.date).toLocaleString()
                    : t("Belum ada cadangan.", "No backup yet.")}
                </p>
                {hero?.live?.campaign === world.campaign && (
                  <button
                    disabled={busy || !!job}
                    onClick={() =>
                      run(async () => {
                        if (
                          backup.version &&
                          !confirm(
                            t(
                              "Timpa cadangan komputer?",
                              "Replace computer backup?",
                            ),
                          )
                        )
                          return;
                        setBackup(
                          await request<Archive>("/archive", {
                            campaign: world.campaign,
                            version: backup.version,
                            save: hero,
                          }),
                        );
                      })
                    }
                  >
                    {t("Simpan ke komputer", "Save to computer")}
                  </button>
                )}
                {backup.save && (
                  <button
                    disabled={busy || !!job}
                    onClick={() =>
                      run(async () => {
                        const g = decode(JSON.stringify(backup.save));
                        if (
                          g.live?.campaign !== world.campaign ||
                          !world.actors.some((x) => x.id === g.live?.actor)
                        )
                          throw Error();
                        if (
                          confirm(
                            t(
                              "Ganti autosave lokal? Dunia server tetap berjalan.",
                              "Replace local autosave? The server world stays current.",
                            ),
                          )
                        )
                          restore(
                            withLive(g, {
                              ...g.live,
                              state: snapshot(world, g.live.actor),
                            }),
                          );
                      })
                    }
                  >
                    {t("Pulihkan autosave", "Restore autosave")}
                  </button>
                )}
              </>
            )}
          </details>
        )}
        {hero && bind && world && (
          <div>
            {hero.live?.campaign === world.campaign &&
            world.actors.some((v) => v.id === hero.live?.actor) ? (
              <small>
                {t("Karakter terhubung · ", "Linked hero · ")}
                {hero.name}
              </small>
            ) : (
              <>
                <small>
                  {t(
                    "Preset server level 3. HP dan barang lokal tetap terpisah.",
                    "Level 3 server preset. Local HP and items stay separate.",
                  )}
                </small>
                <button
                  disabled={
                    busy ||
                    !!job ||
                    !!world.fight ||
                    !hero.hp ||
                    !!hero.life?.soul ||
                    !!hero.tides?.arena ||
                    !!draft.trim()
                  }
                  onClick={() =>
                    run(async () => {
                      const r = await request<{ id: string }>("/hero", {
                        campaign: world.campaign,
                        name: hero.name,
                        race: hero.race,
                        variant: hero.variant,
                        background: hero.background,
                        class: classes[hero.role],
                      });
                      await sync(true, {
                        actor: r.id,
                        campaign: world.campaign,
                      });
                      I(r.id);
                      R(undefined);
                      S("");
                    })
                  }
                >
                  {t("Hubungkan ", "Link ")}
                  {hero.name}
                </button>
              </>
            )}
          </div>
        )}
        <p role="status">{busy ? t("Menunggu…", "Waiting…") : problem}</p>
        {world && !world.session && !job && (
          <button
            disabled={busy}
            onClick={() =>
              run(async () => {
                await request("/start", { campaign: world.campaign });
                await sync();
              })
            }
          >
            {t("Mulai sesi server", "Start server session")}
          </button>
        )}
        {world && !world.actors.length && (
          <p>
            {t(
              "Buat karakter di campaign server terlebih dahulu.",
              "Create a character in the server campaign first.",
            )}
          </p>
        )}
        {world?.scene && (
          <article>
            {world.scene}
            <p>{world.exits?.join(" · ")}</p>
          </article>
        )}
        {world?.world && <WorldLedger data={world} l={l} />}
        {world && (
          <Cast
            hero={hero}
            l={l}
            world={world}
            canGift={actor?.gift}
            order={
              busy || job || draft.trim() || !valid || world.fight
                ? undefined
                : (command) => {
                    D(command);
                    document.getElementById("live-action")?.focus();
                  }
            }
            talk={
              busy || job
                ? undefined
                : (line) => {
                    D(draft.trim() ? draft + " " + line : line);
                    document.getElementById("live-action")?.focus();
                  }
            }
          />
        )}
        {world?.history && <article>{world.history}</article>}
        {world && world.npcs.length > 0 && (
          <details>
            <summary>{t("Ingatan NPC", "NPC memories")}</summary>
            {world.npcs.map((n, i) => (
              <p key={i}>
                {n.name} ({n.disposition}) · {n.memory || "—"}
                {n.stand && (
                  <small>
                    {" "}
                    ·{" "}
                    {n.stand === "friendly"
                      ? t("Mendukung", "Supports you")
                      : t("Mengecam", "Denounces you")}
                  </small>
                )}
              </p>
            ))}
          </details>
        )}
        {world?.session && world.opponents && !fight && (
          <details className="residents skirmish">
            <summary>{t("Mulai bentrokan", "Start encounter")}</summary>
            <small>
              {t(
                "Pilih lawan lalu kirim aksi. Serangan pertama memicu inisiatif. Menyerang pengawal menurunkan reputasi.",
                "Choose a foe and send the action to roll initiative. Attacking guards costs reputation.",
              )}
            </small>
            {world.opponents.map((n) => (
              <button
                key={n}
                disabled={!canDraft}
                onClick={() => prepareCombat("/serang " + n)}
              >
                {n}
              </button>
            ))}
          </details>
        )}
      </details>
      {fight && world && (
        <article>
          <label>
            <input
              type="checkbox"
              checked={automatic}
              onChange={(e) => auto(e.target.checked)}
            />
            {t("Giliran rekan otomatis", "Auto companion turns")}
          </label>
          <br />
          {fight.name} · {t("Ronde", "Round")} {fight.round} ·{" "}
          {fight.actors
            ?.map(
              (name, i) =>
                (i === fight.turn ? "✦ " : "") +
                name +
                (fight.initiative?.[i] ? " (" + fight.initiative[i] + ")" : ""),
            )
            .join(", ")}
          {fight.dynamic && (
            <div className="skirmish">
              {fight.foes?.map((f) => (
                <button
                  key={f.name}
                  disabled={!canDraft || turnPath !== "/advance"}
                  onClick={() => prepareCombat("/serang " + f.name)}
                >
                  {t("Serang ", "Attack ")}
                  {f.name} · {f.hp}/{f.max} HP
                </button>
              ))}
              {!!fight.foes?.length && (
                <button
                  disabled={!canDraft || turnPath !== "/advance"}
                  onClick={() => prepareCombat("/mundur")}
                >
                  {t("Mundur", "Retreat")}
                </button>
              )}
            </div>
          )}
          <button
            disabled={
              busy ||
              !!job ||
              ((turnPath === "/monster" || turnPath === "/companion") &&
                !world.remaining)
            }
            onClick={resolveTurn}
          >
            {turnPath === "/companion"
              ? t("Proses giliran rekan", "Resolve companion turn")
              : turnPath === "/initiative"
                ? t("Gulir inisiatif", "Roll initiative")
                : turnPath === "/advance"
                  ? t("Akhiri giliran", "End turn")
                  : t("Proses giliran monster", "Resolve monster turn")}
          </button>
        </article>
      )}
      {embedded && hero && said && answer && (
        <div className="voice">
          {portrait(0, 0, hero)}
          <p>
            <b>{hero.name}</b>
            {said}
          </p>
        </div>
      )}
      {answer && (line || roll || answer.tokens != null) && (
        <article className="answer">
          {line && (
            <>
              {answer.speaker ? (
                <Speaker name={answer.speaker} world={world} />
              ) : (
                <div className="portrait p3" />
              )}
              <b>{answer.speaker || "Sera"}</b>
              <p>{line}</p>
              {answer.speaker && (
                <details>
                  <summary>
                    {t("Kenali", "Get to know")} {answer.speaker}
                  </summary>
                  <Chat
                    key={answer.speaker}
                    name={answer.speaker}
                    visitor={world?.visitors?.find(
                      (v) => v.name === answer.speaker,
                    )}
                    hero={hero}
                    l={l}
                    talk={busy || job || draft ? undefined : (line) => D(line)}
                  />
                </details>
              )}
            </>
          )}
          {roll &&
            Number.isInteger(roll.natural) &&
            roll.natural >= 1 &&
            roll.natural <= 20 && (
              <div>
                <Die value={roll.natural} /> D20 · {roll.natural} → {roll.total}
              </div>
            )}
          <small>
            {answer.tokens != null && answer.tokens + " token "}
            {answer.cost
              ? "≈ $" + answer.cost.toFixed(6)
              : t("· biaya tidak tersedia", "· cost unavailable")}
          </small>
          {pin && line && (
            <button
              disabled={saved}
              onClick={() => {
                pin(line);
                mark(true);
              }}
            >
              {saved
                ? t("Dicatat", "Pinned")
                : t("Catat di Kronik", "Pin to journal")}
            </button>
          )}
        </article>
      )}
      {world && (
        <>
          <details open={embedded ? undefined : true}>
            <summary>
              {t("Detail karakter dan konteks", "Character and context")}
            </summary>
            <label>
              {t("Karakter", "Character")}
              <select
                disabled={embedded || busy || !!job}
                value={id}
                onChange={(e) => {
                  I(e.target.value);
                  R(undefined);
                  D("");
                  S("");
                }}
              >
                {!actor && (
                  <option value="" disabled>
                    {t("Pilih karakter", "Choose character")}
                  </option>
                )}
                {world.actors.map((a) => (
                  <option key={a.id} value={a.id}>
                    {a.name}
                  </option>
                ))}
              </select>
            </label>
            {actor && (
              <p>
                {actor.hp && "HP " + actor.hp.current + "/" + actor.hp.maximum}{" "}
                · {t("Tas", "Inventory")} · {actor.items.join(", ") || "—"}
              </p>
            )}
            {summary && (!hero?.live || hero.live.actor === id) && (
              <button
                disabled={busy || !!job}
                onClick={() => S(summary.slice(0, 1024))}
              >
                {t("Isi dari progres lokal", "Use local progress")}
              </button>
            )}
            <textarea
              rows={3}
              aria-label={t("Konteks", "Context")}
              disabled={busy || !!job}
              maxLength={1024}
              placeholder={t(
                "Situasi saat ini (opsional)",
                "Current scene (optional)",
              )}
              value={scene}
              onChange={(e) => S(e.target.value)}
            />
          </details>
          <textarea
            disabled={busy || !!job}
            maxLength={4096}
            id="live-action"
            placeholder={t("Tindakan bebas", "Free action")}
            value={draft}
            onChange={(e) => D(e.target.value)}
          />
          <button
            className="primary"
            disabled={
              busy ||
              !!fight?.companion ||
              !draft.trim() ||
              !valid ||
              (!world.remaining && (!embedded || !!job || !!world.fight))
            }
            onClick={() => run(safeSend)}
          >
            {!job && embedded && !world.remaining && !fight
              ? t("Gunakan aturan lokal", "Use local rules")
              : job
                ? t("Coba dengan ID sama", "Retry same ID")
                : t("Kirim aksi", "Send action")}
          </button>
          {job && !busy && (
            <button
              onClick={() =>
                run(async () => {
                  pending(job.campaign).clear(job);
                  J(null);
                  D("");
                  S("");
                  await sync();
                })
              }
            >
              {t(
                "Lupakan permintaan di browser ini",
                "Forget request in this browser",
              )}
            </button>
          )}
        </>
      )}
    </section>
  );
}
