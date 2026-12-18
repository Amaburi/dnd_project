import { clock, day, advance } from "./clock.ts";
import { catalog } from "./catalog.ts";
import type { Game } from "./game.ts";
import { homeLife } from "./life.ts";
export const locals = ["Vey", "Elara", "Bram", "Thir"];
export type Contract = { from: number; to: number; kind: number; when: number };
type RecordEntry = Contract & {
  result: number;
  roll: number;
  bonus: number;
  paid: number;
};
export type Ledger = {
  trust: number[];
  coins: number;
  active?: Contract;
  history: RecordEntry[];
};
export const fresh = (): Ledger => ({
  trust: [0, 0, 0, 0],
  coins: 0,
  history: [],
});
function inRange(v: number, max: number, min = 0) {
  return Number.isInteger(v) && v >= min && v <= max;
}
function valid(c: Contract) {
  return (
    !!c &&
    inRange(c.from, 3) &&
    inRange(c.to, 3) &&
    c.from !== c.to &&
    inRange(c.kind, 3) &&
    inRange(c.when, 999999, 1)
  );
}
export function validLedger(q: Ledger) {
  return (
    !!q &&
    Array.isArray(q.trust) &&
    q.trust.length === 4 &&
    q.trust.every((n) => inRange(n, 5, -5)) &&
    inRange(q.coins, 999999) &&
    (q.active === undefined || valid(q.active)) &&
    Array.isArray(q.history) &&
    q.history.length <= 30 &&
    q.history.every(
      (h) =>
        valid(h) &&
        inRange(h.result, 3, 1) &&
        inRange(h.roll, 20) &&
        inRange(h.bonus, 10) &&
        inRange(h.paid, 20),
    )
  );
}
export function offer(g: Game) {
  const { port: from } = g.life ?? { ...homeLife(), ...g.trip },
    when = day(g),
    q = g.ledger ?? fresh();
  const seed =
    when +
    from +
    (g.realm?.cargo ?? 0) +
    2 * (g.realm?.rule ?? 0) +
    (g.realm?.pact ?? 0) +
    q.trust[from] +
    5;
  return { from, when, to: (from + 1 + (seed % 3)) % 4, kind: seed % 4 };
}
export function bonus(g: Game, c: Contract) {
  const q = g.ledger ?? fresh();
  return 2 + Math.max(0, q.trust[c.to]) + ((g.outfit ?? 0) === c.kind ? 3 : 0);
}
export const reward = (q: Ledger, c: Contract) =>
  6 + Math.max(0, q.trust[c.from]);
export function task(
  g: Game,
  event: "take" | "deliver" | "sell" | "repair" | "buy",
  die = () => 1 + Math.floor(Math.random() * 20),
): Game {
  if ((!g.unified && g.scene !== "end") || !g.hp || g.life?.soul) return g;
  const { port } = g.life ?? { ...homeLife(), ...g.trip },
    old = g.ledger ?? fresh(),
    q = { ...old, trust: [...old.trust] },
    c = q.active;
  if (event === "buy" && q.coins >= 5 && g.potions < 2)
    return {
      ...g,
      ledger: { ...q, coins: q.coins - 5 },
      potions: g.potions + 1,
    };
  if (event === "repair" && q.trust[port] < 0 && q.coins >= 3) {
    q.coins -= 3;
    q.trust[port]++;
  } else if (
    event === "take" &&
    !c &&
    q.trust[port] > -2 &&
    !q.history.some((h) => h.when === day(g) && h.from === port)
  )
    q.active = offer(g);
  else if (c && c.to === port && (event === "deliver" || event === "sell")) {
    const roll = event === "deliver" ? die() : 0,
      b = bonus(g, c);
    const result = event === "sell" ? 3 : roll + b >= 12 ? 1 : 2;
    const paid = result === 3 ? 14 : result === 1 ? reward(q, c) : 3;
    for (const i of [c.from, c.to])
      q.trust[i] = Math.max(
        -5,
        Math.min(
          5,
          q.trust[i] +
            (result === 3 ? (i === c.from ? -2 : -1) : result === 1 ? 1 : 0),
        ),
      );
    q.coins = Math.min(999999, q.coins + paid);
    q.history = [{ ...c, roll, bonus: b, result, paid }, ...q.history].slice(
      0,
      30,
    );
    delete q.active;
  } else return g;
  return advance({ ...g, ledger: q }, 10);
}
export const parcels = [
  ["segel lilin", "peti perak", "surat rahasia", "peta bintang"],
  ["wax seal", "silver chest", "secret letter", "star chart"],
];
export const gear = [
  ["Kunci +1", "Balasan −1 HP", "Lagu +2", "Urai sihir +2"],
  ["Lock +1", "Counter damage −1", "Song +2", "Unweave +2"],
];
export function context(g: Game) {
  const x = g.life ?? { ...homeLife(), ...g.trip },
    q = g.ledger ?? fresh(),
    c = q.active;
  return JSON.stringify({
    mastery: g.tides?.skills,
    trials: g.tides?.won,
    hero: g.name,
    class: Object.keys(catalog.roles)[g.role],
    variant: g.variant,
    background: g.background,
    race: g.race,
    scene: g.scene,
    offlineHp: g.hp,
    port: ["Tower", "Aruna", "Velis", "Namar"][x.port],
    calendar: clock(g, 1).text,
    partner: ["", "Kael", "Lyra"][x.partner],
    familyStage: x.family,
    politics: g.realm,
    outfit: gear[1][g.outfit ?? 0],
    trust: Object.fromEntries(locals.map((n, i) => [n, q.trust[i]])),
    gold: q.coins,
    delivery: c && [locals[c.from], locals[c.to], parcels[1][c.kind]],
    recent: q.history
      .slice(0, 3)
      .map((h) => [
        locals[h.from],
        locals[h.to],
        ["", "delivered", "delayed", "sold"][h.result],
      ]),
  });
}
