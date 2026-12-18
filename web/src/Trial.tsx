import { crossing } from "./clock.ts";
import { art, ids, region, roster } from "./roster";
import { useState } from "react";
import {
  Sparkles,
  Waves,
  Shield,
  Heart,
  Music,
  FlaskConical,
} from "lucide-react";
import {
  allowed,
  awaken,
  costs,
  health,
  init,
  intent,
  moves,
  names,
  play,
  points,
  stats,
  train,
} from "./tides";
import { journey } from "./life";
import { ports } from "./Story";
import { Die } from "./Die";
import type { Game } from "./game";
type Props = { g: Game; l: number; change: (g: Game) => void };
const labels = [
  ["Percik", "Gelombang", "Lindung", "Pulih", "Nyanyian", "Ramuan"],
  ["Spark", "Wave", "Ward", "Mend", "Song", "Potion"],
];
function spellInfo(g: Game, l: number) {
  const s = stats(g);
  return [
    "d20 +" + s.bonus + " · DC 11",
    s.wave + " DMG",
    (l ? "Block " : "Blok ") + s.shield,
    "+" + s.mend + " HP",
    s.song + " DMG",
    "+5 HP × " + g.potions,
  ];
}
function Record({ g, l }: { g: Game; l: number }) {
  const h = g.tides?.last;
  if (!h) return null;
  return (
    <div className="tlog" key={h.turn} aria-live="polite">
      {h.roll > 0 && <Die value={h.roll} />}
      <span>
        {labels[l][moves.indexOf(h.move)]}
        {h.roll > 0
          ? " · " + h.roll + " + " + h.bonus + " = " + (h.roll + h.bonus)
          : ""}
        <br />
        {l ? "Foe" : "Musuh"} −{h.damage}
        {h.regen ? " +" + h.regen : ""} · {l ? "You" : "Kamu"} −{h.lost}
        {h.healed ? " +" + h.healed : ""} HP
      </span>
    </div>
  );
}
export function Trial({ g, l, change }: Props) {
  const a = g.tides!.arena!,
    e = intent(a),
    info = spellInfo(g, l);
  const plans = l
    ? [
        "Surge",
        "Riptide",
        "Shell · halves damage except Song",
        "Siphon · −2 focus unless warded",
        "Bloom · +3 HP unless hit by Wave",
      ]
    : [
        "Arus",
        "Pusaran",
        "Cangkang · separuh dampak kecuali Nyanyian",
        "Serap · −2 fokus kecuali dilindungi",
        "Mekar · +3 HP kecuali terkena Gelombang",
      ];
  return (
    <section className="trial glass">
      <div className={art(a.id)}>
        <div>
          <small>
            {ports(l)[region(a.id)]} · {l ? "Round" : "Ronde"} {a.round}
          </small>
          <h2>{names[l][a.id]}</h2>
          <progress max={health[a.id]} value={a.hp} /> {a.hp}/{health[a.id]}
        </div>
      </div>
      <div className="moves">
        <div className="plan">
          {l ? "Next" : "Berikutnya"} · {plans[e.kind]} · −
          {e.power - Number(g.outfit === 1)} HP
        </div>
        <div className="vitals">
          <strong>
            {g.name} · {g.hp}/12 HP
          </strong>
          <span>
            {l ? "Focus" : "Fokus"} {a.focus}/5
          </span>
        </div>
        <progress max={12} value={g.hp} />
        <div className="runes">
          {moves.map((m, i) => {
            const Icon = [Sparkles, Waves, Shield, Heart, Music, FlaskConical][
              i
            ];
            return (
              <button
                key={m}
                disabled={!allowed(g, m)}
                onClick={() => change(play(g, m))}
              >
                <Icon size={18} />
                <span>
                  {labels[l][i]}{" "}
                  {i === 0
                    ? "+1"
                    : i === 2
                      ? "+2"
                      : costs[i]
                        ? "−" + costs[i]
                        : ""}
                  {i !== 5 ? " ✦" : ""}
                  <small>{info[i]}</small>
                </span>
              </button>
            );
          })}
        </div>
        <Record g={g} l={l} />
        <small>
          {l
            ? "Ward needs one turn to recharge and weakens the next enemy move. Spark deals 1 on a miss, 4 on a hit, 8 on a natural 20."
            : "Lindung melemahkan aksi musuh berikutnya dan perlu jeda satu giliran. Percik memberi 1 saat gagal, 4 saat berhasil, 8 saat dadu 20."}
        </small>
        <button onClick={() => change(play(g, "flee"))}>
          {l ? "Retreat" : "Mundur"}
        </button>
      </div>
    </section>
  );
}
export function Grimoire({ g, l, change }: Props) {
  const t = g.tides ?? init(),
    port = g.life?.port ?? 0,
    [i, I] = useState(port);
  const zone = region(i),
    tip = roster[i][3 + l];
  return (
    <section className="tome">
      <div className={art(i)}>
        <div>
          <small>
            {ports(l)[zone]} · {health[i]} HP
          </small>
          <h3>{names[l][i]}</h3>
        </div>
      </div>
      <small>
        {l ? "Bestiary" : "Bestiari"} · {t.won.length}/20
      </small>
      <div className="routes">
        {ports(l).map((p, j) => (
          <button key={j} aria-pressed={zone === j} onClick={() => I(j)}>
            {p} · {ids(j).filter((id) => t.won.includes(id)).length}/5
          </button>
        ))}
      </div>
      <div className="bestiary">
        {ids(zone).map((j) => (
          <button key={j} aria-pressed={j === i} onClick={() => I(j)}>
            {t.won.includes(j) ? "✦ " : ""}
            <span className={art(j)} /> {names[l][j]}
          </button>
        ))}
      </div>
      <p>{tip}</p>
      {g.scene !== "end" ? (
        <p>
          {l
            ? "Finish the tower to unlock trials."
            : "Selesaikan menara untuk membuka ujian."}
        </p>
      ) : zone === port ? (
        <button className="primary" onClick={() => change(awaken(g, i))}>
          {l ? "Start trial" : "Mulai ujian"} · {g.hp}/12 HP
        </button>
      ) : (
        <button onClick={() => change(journey(g, "port" + zone))}>
          {l ? "Sail to " : "Berlayar ke "}
          {ports(l)[zone]} · {crossing(g, zone, l)}
        </button>
      )}
      <p>
        {l
          ? "First wins grant 5 gold each and one point for the first six creatures. Defeat restores 6 HP."
          : "Tiap monster baru yang ditaklukkan memberi 5 emas. Enam pertama juga memberi 1 poin masing-masing. Kalah kembali dengan 6 HP."}
      </p>
      <h3>
        {l ? "Mastery" : "Penguasaan"} · {points(t)} ✦
      </h3>
      {t.skills.map((v, j) => (
        <button
          key={j}
          disabled={!points(t) || v >= 2}
          onClick={() => change(train(g, j))}
        >
          {
            (l
              ? ["Spark roll", "Ward & Mend", "Wave & Song"]
              : ["Dadu Percik", "Lindung & Pulih", "Gelombang & Nyanyian"])[j]
          }{" "}
          · {v}/2 {v < 2 ? "＋" : ""}
        </button>
      ))}
      <details>
        <summary>{l ? "Spellbook" : "Daftar mantra"}</summary>
        {spellInfo(g, l).map((v, j) => (
          <p key={j}>
            {labels[l][j]} · {v} {costs[j] ? " · −" + costs[j] + " ✦" : ""}
          </p>
        ))}
      </details>
    </section>
  );
}
export function Result({ g, l }: { g: Game; l: number }) {
  const t = g.tides;
  if (!t?.outcome) return null;
  return (
    <div className="verdict">
      {names[l][t.lastId!]} ·{" "}
      {
        (l
          ? { win: "Victory", loss: "Defeat", flee: "Retreated" }
          : { win: "Menang", loss: "Kalah", flee: "Mundur" })[t.outcome]
      }{" "}
      · {points(t)} ✦<Record g={g} l={l} />
    </div>
  );
}
