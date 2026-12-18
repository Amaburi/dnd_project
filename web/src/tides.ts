import { advance } from "./clock.ts";
import type { Game } from "./game.ts";
import { specialty } from "./game.ts";
import { region, roster, tactic } from "./roster.ts";
import { fresh } from "./quests.ts";
export const names = [roster.map((v) => v[0]), roster.map((v) => v[1])];
export const health = roster.map((v) => v[2]);
export const moves = [
  "spark",
  "wave",
  "ward",
  "mend",
  "song",
  "potion",
] as const;
export type Move = (typeof moves)[number];
export const costs = [0, 2, 0, 2, 3, 0];
export type Arena = {
  id: number;
  hp: number;
  focus: number;
  round: number;
  prev?: Move;
  friend?: number;
};
type Trace = {
  move: Move;
  roll: number;
  bonus: number;
  damage: number;
  lost: number;
  healed: number;
  regen: number;
  turn: number;
};
export type Tides = {
  won: number[];
  skills: number[];
  arena?: Arena;
  last?: Trace;
  outcome?: "win" | "loss" | "flee";
  lastId?: number;
};
export const init = (): Tides => ({ won: [], skills: [0, 0, 0] });
export const points = (t: Tides) =>
  Math.min(6, t.won.length) - t.skills.reduce((a, b) => a + b, 0);
function num(n: number, max: number, min = 0) {
  return Number.isInteger(n) && n >= min && n <= max;
}
export function validTides(t: Tides, g: Game) {
  if (
    !t ||
    !Array.isArray(t.won) ||
    t.won.length > 20 ||
    new Set(t.won).size !== t.won.length ||
    !t.won.every((i) => num(i, 19)) ||
    !Array.isArray(t.skills) ||
    t.skills.length !== 3 ||
    !t.skills.every((i) => num(i, 2)) ||
    points(t) < 0
  )
    return false;
  const a = t.arena,
    h = t.last;
  return (
    g.scene === "end" &&
    (t.outcome === undefined ||
      (["win", "loss", "flee"].includes(t.outcome) && num(t.lastId!, 19))) &&
    (a === undefined ||
      (!!a &&
        g.hp > 0 &&
        !g.life?.soul &&
        !t.outcome &&
        region(a.id) === (g.life?.port ?? 0) &&
        num(a.id, 19) &&
        (a.friend === undefined || num(a.friend, 2)) &&
        num(a.hp, health[a.id], 1) &&
        num(a.focus, 5) &&
        num(a.round, 99999, 1) &&
        (a.prev === undefined || moves.includes(a.prev)))) &&
    (h === undefined ||
      (!!h &&
        moves.includes(h.move) &&
        num(h.roll, 20) &&
        num(h.bonus, 15) &&
        num(h.turn, 99999, 1) &&
        [h.damage, h.lost, h.healed, h.regen].every((n) => num(n, 30))))
  );
}
export function train(g: Game, i: number) {
  const t = g.tides ?? init();
  if (
    !g.hp ||
    g.scene !== "end" ||
    t.arena ||
    !num(i, 2) ||
    !points(t) ||
    t.skills[i] >= 2
  )
    return g;
  return {
    ...g,
    tides: { ...t, skills: t.skills.map((v, j) => v + Number(i === j)) },
  };
}
export function awaken(g: Game, id = g.life?.port ?? 0): Game {
  if (g.scene !== "end" || g.life?.soul || !g.hp || g.tides?.arena) return g;
  if (!num(id, 19) || region(id) !== (g.life?.port ?? 0)) return g;
  return {
    ...g,
    camp: g.camp ? { ...g.camp, friend: 0 } : undefined,
    tides: {
      ...(g.tides ?? init()),
      last: undefined,
      outcome: undefined,
      arena: {
        id,
        hp: health[id],
        round: 1,
        friend: g.camp?.friend ?? 0,
        focus: g.camp?.friend === 2 ? 4 : 3,
      },
    },
  };
}
export function intent(a: Arena) {
  if (a.prev === "ward") return { kind: 0, power: 2, regen: 0 };
  const kind = tactic(a.id, a.round, a.focus, a.hp, a.prev);
  return { kind, power: [3, 5, 2, 3, 2][kind], regen: kind === 4 ? 3 : 0 };
}
export function stats(g: Game) {
  const t = g.tides ?? init(),
    s = specialty[g.role];
  return {
    bonus: 3 + t.skills[0] + Number(s === 0) + Number((g.outfit ?? 0) === 0),
    shield:
      4 +
      Number((t.arena?.friend ?? g.camp?.friend) === 1) +
      t.skills[1] +
      Number(s === 1),
    wave: 5 + t.skills[2] + Number(g.outfit === 3),
    song: 7 + t.skills[2] + Number(g.outfit === 2) + Number(s === 2),
    mend: 5 + t.skills[1],
  };
}
export function allowed(g: Game, m: Move) {
  const a = g.tides?.arena;
  return (
    !!a &&
    moves.includes(m) &&
    a.focus >= costs[moves.indexOf(m)] &&
    !(m === "ward" && a.prev === "ward") &&
    !(m === "mend" && g.hp === 12) &&
    !(m === "potion" && (!g.potions || g.hp === 12))
  );
}
export function play(
  g: Game,
  m: Move | "flee",
  die = () => 1 + Math.floor(Math.random() * 20),
): Game {
  const t = g.tides,
    a = t?.arena;
  if (!t || !a) return g;
  if (m !== "flee" && !allowed(g, m)) return g;
  const finished = { ...t, arena: undefined, lastId: a.id };
  g = advance(g, 1);
  if (m === "flee")
    return { ...g, tides: { ...finished, last: undefined, outcome: "flee" } };

  const s = stats(g),
    e = intent(a),
    roll = m === "spark" ? die() : 0;
  const raw =
    m === "spark"
      ? roll === 20
        ? 8
        : roll + s.bonus >= 11
          ? 4
          : 1
      : m === "wave"
        ? s.wave
        : m === "song"
          ? s.song
          : 0;
  const damage = Math.min(
    a.hp,
    e.kind === 2 && m !== "song" ? Math.ceil(raw / 2) : raw,
  );
  const alive = damage < a.hp;
  const regen =
    alive && m !== "wave" ? Math.min(e.regen, health[a.id] - a.hp + damage) : 0;
  const healed = Math.min(
    12 - g.hp,
    m === "mend" ? s.mend : m === "potion" ? 5 : 0,
  );
  const lost = alive
    ? Math.min(
        g.hp + healed,
        Math.max(
          0,
          e.power - Number(g.outfit === 1) - (m === "ward" ? s.shield : 0),
        ),
      )
    : 0;
  const hp = g.hp + healed - lost;
  const focus = Math.max(
    0,
    Math.min(
      5,
      a.focus -
        costs[moves.indexOf(m)] +
        (m === "spark" ? 1 : m === "ward" ? 2 : 0) -
        (e.kind === 3 && m !== "ward" ? 2 : 0),
    ),
  );
  const last = {
    move: m,
    roll,
    bonus: s.bonus,
    damage,
    lost,
    healed,
    regen,
    turn: a.round,
  };
  const next = { ...g, hp, potions: g.potions - Number(m === "potion") };
  if (!alive)
    return {
      ...next,
      ledger: t.won.includes(a.id)
        ? g.ledger
        : {
            ...(g.ledger ?? fresh()),
            coins: Math.min(999999, (g.ledger?.coins ?? 0) + 5),
          },
      tides: {
        ...finished,
        last,
        outcome: "win",
        won: [...new Set([...t.won, a.id])],
      },
    };
  if (!hp || a.round >= 99999)
    return { ...next, hp: 6, tides: { ...finished, last, outcome: "loss" } };
  return {
    ...next,
    tides: {
      ...t,
      last,
      arena: {
        id: a.id,
        hp: a.hp - damage + regen,
        focus,
        round: a.round + 1,
        prev: m,
      },
    },
  };
}
