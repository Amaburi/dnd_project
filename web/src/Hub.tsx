import { clock } from "./clock.ts";
import { useState, type ReactNode } from "react";
import { base, prices, trades, campAction, type Event } from "./camp";
import { locals, parcels } from "./quests";
import { ports } from "./Story";
import { ids } from "./roster";
import { stats, points, init } from "./tides";
import { tile } from "./Details";
import type { Game } from "./game";
export function Goals({
  g,
  l,
  open,
}: {
  g: Game;
  l: number;
  open: (s: string) => void;
}) {
  const tr = (a: string, b: string) => (l ? b : a),
    c = g.ledger?.active,
    r = g.realm,
    p = ports(l),
    i = g.life?.port ?? 0,
    j = !r?.cargo ? 2 : !r.pact ? 3 : 1;
  if (g.tides?.arena || g.scene !== "end" || !g.hp) return null;
  return (
    <section className="goals">
      <h3>{tr("Tujuan", "Objectives")}</h3>
      <button onClick={() => open("explore")}>
        {c
          ? parcels[l][c.kind] +
            " → " +
            locals[c.to] +
            " · " +
            (c.to === i ? tr("Serahkan sekarang", "Deliver now") : p[c.to])
          : tr("Cari tugas di ", "Find work at ") + p[i]}
      </button>
      <button onClick={() => open("realm")}>
        {r?.rule
          ? tr("✓ Sidang selesai", "✓ Assembly closed")
          : (l
              ? ["", "Pledge allegiance", "Assign grain", "Choose an oath"]
              : ["", "Tentukan pemimpin", "Bagikan gandum", "Pilih sumpah"])[
              j
            ] +
            " · " +
            p[j]}
      </button>
      <button onClick={() => open("tome")}>
        {tr("Ujian", "Trials")} · {g.tides?.won.length ?? 0}/20
      </button>
    </section>
  );
}
export function Report({ g, l }: { g: Game; l: number }) {
  const s = stats(g),
    t = g.tides ?? init();
  return (
    <article className="report">
      <strong>
        {l ? "Trials" : "Ujian"} · {t.won.length}/20 · {points(t)} ✦
      </strong>
      <p>
        {l ? "Spark" : "Percik"} +{s.bonus} · {l ? "Ward" : "Lindung"}{" "}
        {s.shield} · {l ? "Mend" : "Pulih"} +{s.mend}
        <br />
        {l ? "Wave" : "Gelombang"} {s.wave} · {l ? "Song" : "Nyanyian"} {s.song}
      </p>
      <small>
        {l ? "Gold" : "Emas"} {g.ledger?.coins ?? 0} · {l ? "Rations" : "Bekal"}{" "}
        {g.camp?.food ?? 1} · {l ? "Deliveries logged" : "Catatan kiriman"}{" "}
        {g.ledger?.history.length ?? 0}
      </small>
    </article>
  );
}
export function Route({ g, l, i }: { g: Game; l: number; i: number }) {
  const c = g.ledger?.active;
  return (
    <div className="routeInfo">
      {locals[i]} · {l ? "Trust" : "Kepercayaan"} {g.ledger?.trust[i] ?? 0} ·{" "}
      {l ? "Trials" : "Ujian"}{" "}
      {ids(i).filter((n) => g.tides?.won.includes(n)).length}/5
      {c?.to === i && <strong> ✦ {parcels[l][c.kind]}</strong>}
    </div>
  );
}
export function Hub({
  g,
  l,
  change,
  face,
}: {
  g: Game;
  l: number;
  change: (v: Game) => void;
  face: (i: number, m: number, g?: Game) => ReactNode;
}) {
  const [shop, S] = useState(false),
    [who, W] = useState(g.camp?.friend || 1),
    [msg, M] = useState("");
  const c = g.camp ?? base(),
    tr = (a: string, b: string) => (l ? b : a),
    i = g.life?.port ?? 0,
    season = clock(g, l).text;
  const action = (e: Event, label: string) => {
    const v = campAction(g, e);
    return (
      <button
        key={e}
        disabled={v === g}
        onClick={() => {
          change(v);
          M(label + " ✓");
        }}
      >
        {label}
      </button>
    );
  };
  return (
    <section className="haven">
      <div className={"panorama " + (shop ? "market" : "firelight")}>
        <strong>
          {ports(l)[i]} · {season}
        </strong>
      </div>
      <div className="gender">
        {[tr("Kemah", "Camp"), tr("Pedagang", "Merchant")].map((n, j) => (
          <button
            key={n}
            aria-pressed={Number(shop) === j}
            onClick={() => {
              S(!!j);
              M("");
            }}
          >
            {n}
          </button>
        ))}
      </div>
      <strong>
        {g.ledger?.coins ?? 0} {tr("emas", "gold")} · {tr("Bekal", "Food")}{" "}
        {c.food}/5 · {tr("Ramuan", "Potions")} {g.potions}/2
      </strong>
      <small role="status">{msg}</small>
      {shop ? (
        <>
          <div className="visitor">
            {tile(12 + [0, 2, 1, 3][i], "items")}
            {locals[i]}
          </div>
          <p>
            {tr(
              "Bekal termurah di Velis. Kepercayaan +2 membuka diskon tenda.",
              "Velis has cheap rations. Trust +2 unlocks a tent discount.",
            )}
          </p>
          {trades.map((e, j) =>
            action(
              e,
              (l
                ? [
                    "Buy food",
                    "Buy potion",
                    "Pitch tent",
                    "Sell food",
                    "Sell potion",
                  ]
                : [
                    "Beli bekal",
                    "Beli ramuan",
                    "Bangun tenda",
                    "Jual bekal",
                    "Jual ramuan",
                  ])[j] +
                " · " +
                (j < 3 ? "−" : "+") +
                prices(g)[j],
            ),
          )}
        </>
      ) : (
        <>
          {action(
            "rest",
            tr("Makan · 1 bekal", "Eat · 1 ration") +
              " · " +
              g.hp +
              "/12 HP → " +
              Math.min(12, g.hp + (c.tent ? 12 : 6)),
          )}
          <div className="gender">
            {["Kael", "Lyra"].map((n, j) => (
              <button
                key={n}
                aria-pressed={who === j + 1}
                onClick={() => {
                  W(j + 1);
                  M("");
                }}
              >
                {n}
              </button>
            ))}
          </div>
          <div className="campFace" key={who}>
            {face(
              who,
              g.life?.partner === who ? 6 : c.friend === who ? 1 : 0,
              g,
            )}
          </div>
          <p>
            {who === 1
              ? tr(
                  "Aku akan berjaga. Besok, kau bisa memanggil perisai yang lebih kuat.",
                  "I’ll stand watch. Tomorrow, your ward will be stronger.",
                )
              : tr(
                  "Dengarkan irama ombak. Kita mulai ujian dengan satu fokus ekstra.",
                  "Listen to the waves. We start the trial with one extra focus.",
                )}
          </p>
          {action(
            who === 1 ? "kael" : "lyra",
            who === 1
              ? tr("Berjaga · Lindung +1", "Watch · Ward +1")
              : tr("Bernyanyi · Fokus +1", "Sing · Focus +1"),
          )}
          <small>
            {tr(
              "Satu teman per musim untuk ujian berikutnya",
              "One companion per season for the next trial",
            )}{" "}
            · {["—", "Kael", "Lyra"][c.friend]}
          </small>
        </>
      )}
    </section>
  );
}
