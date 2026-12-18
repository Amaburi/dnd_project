import { clock, advance, day } from "./clock.ts";
import type { Game } from "./game.ts";
import { fresh } from "./quests.ts";
export const base = () => ({ food: 1, tent: false, friend: 0, season: 0 });
export type Camp = ReturnType<typeof base>;
export function validCamp(c: Camp) {
  return (
    !!c &&
    Number.isInteger(c.food) &&
    c.food >= 0 &&
    c.food <= 5 &&
    typeof c.tent === "boolean" &&
    [0, 1, 2].includes(c.friend) &&
    Number.isInteger(c.season) &&
    c.season >= 0 &&
    c.season <= 999999
  );
}
export function prices(g: Game) {
  const i = g.life?.port ?? g.trip?.port ?? 0,
    trust = g.ledger?.trust[i] ?? 0;
  const discount =
    g.bargain?.port === i && g.bargain.day === day(g) && g.bargain.discount
      ? 1
      : 0;
  return [
    (i === 2 ? 2 : 3) - discount,
    5 - discount,
    (trust >= 2 ? 9 : 12) - discount,
    1,
    3,
  ];
}
export const trades = [
  "food",
  "potion",
  "tent",
  "sellFood",
  "sellPotion",
] as const;
export type Event =
  (typeof trades)[number] | "haggle" | "rest" | "kael" | "lyra";
export function campAction(g: Game, e: Event): Game {
  if (
    (g.scene !== "end" &&
      (!g.unified ||
        ["open", "forced", "hit", "miss"].includes(g.scene) ||
        ["rest", "kael", "lyra"].includes(e))) ||
    !g.hp ||
    g.life?.soul ||
    g.tides?.arena
  )
    return g;
  const camp = { ...(g.camp ?? base()) },
    ledger = { ...(g.ledger ?? fresh()) };
  let { hp, potions } = g;
  if (e === "haggle") {
    if (g.bargain?.day === day(g)) return g;
    const port = g.life?.port ?? g.trip?.port ?? 0;
    const next = advance(g, 10);
    return {
      ...next,
      bargain: { day: day(next), port, discount: ledger.trust[port] >= 0 },
    };
  }
  if (e === "rest") {
    if (!camp.food || hp >= 12) return g;
    camp.food--;
    hp = Math.min(12, hp + (camp.tent ? 12 : 6));
  } else if (e === "kael" || e === "lyra") {
    const season = clock(g).serial;
    if (camp.season === season || camp.friend) return g;
    camp.season = season;
    camp.friend = e === "kael" ? 1 : 2;
  } else {
    const i = trades.indexOf(e),
      cost = prices(g)[i];
    if (i < 0 || (i < 3 && ledger.coins < cost)) return g;
    if (e === "food" && camp.food < 5) camp.food++;
    else if (e === "potion" && potions < 2) potions++;
    else if (e === "tent" && !camp.tent) camp.tent = true;
    else if (e === "sellFood" && camp.food) camp.food--;
    else if (e === "sellPotion" && potions) potions--;
    else return g;
    if (i < 3 && g.bargain?.port === (g.life?.port ?? g.trip?.port ?? 0))
      g = { ...g, bargain: { ...g.bargain, discount: false } };
    ledger.coins += i < 3 ? -cost : cost;
    if (ledger.coins > 999999) return g;
  }
  return advance({ ...g, hp, potions, camp, ledger }, e === "rest" ? 480 : 10);
}
