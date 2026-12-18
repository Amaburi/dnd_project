import { advance, now, travelMinutes, clock } from "./clock.ts";
import type { Game } from "./game.ts";
export const homeLife = () => ({
  port: 0,
  kael: 0,
  lyra: 0,
  partner: 0,
  family: 0,
  soul: 0,
  season: 1,
});
export type Life = ReturnType<typeof homeLife>;
export function validLife(x: Life) {
  const ranges = {
    port: 3,
    kael: 3,
    lyra: 3,
    partner: 2,
    family: 4,
    soul: 2,
    season: 999999,
  };
  return (
    !!x &&
    Object.entries(ranges).every(([k, n]) => {
      const v = x[k as keyof Life];
      return Number.isInteger(v) && v >= 0 && v <= n;
    }) &&
    x.season > 0 &&
    (!x.family || !!x.partner) &&
    (!x.partner || (x.partner === 1 ? x.kael : x.lyra) === 3) &&
    (!x.soul || x.port === 3)
  );
}
export function journey(g: Game, event: string): Game {
  if (g.scene !== "end") {
    const x = g.trip ?? homeLife();
    if (
      !g.unified ||
      !g.hp ||
      !/^port[0-3]$/.test(event) ||
      x.port === Number(event[4]) ||
      x.season >= 999999
    )
      return g;
    const port = Number(event[4]),
      next = advance(g, travelMinutes(g, port));
    return next === g
      ? g
      : { ...next, trip: { port, season: clock(next).serial } };
  }
  const x = { ...(g.life ?? homeLife()) };
  let hp = g.hp;
  if (x.soul === 2) return g;
  if (x.soul === 1) {
    if (event === "ritual") {
      hp = g.realm?.pact === 1 ? 4 : g.realm?.pact === 2 ? 8 : 6;
      x.soul = 0;
      x.port = 0;
    } else if (event === "sever") x.soul = 2;
    else return g;
  } else if (/^port[0-3]$/.test(event) && x.port !== Number(event[4])) {
    x.port = Number(event[4]);
    const next = advance({ ...g, life: x }, travelMinutes(g, x.port));
    if (next.minutes === g.minutes) return g;
    return { ...next, life: { ...next.life!, season: clock(next).serial } };
  } else if (event === "veil" && x.port === 3) {
    x.soul = 1;
    hp = 0;
  } else if (event === "child" && x.partner && !x.family) x.family = 1;
  else if (event === "begin" && x.family === 1) x.family = 2;
  else if (event === "adopt" && x.family === 1) x.family = 4;
  else if (event === "wait" && x.family === 1) x.family = 0;
  else if (event === "kael" || event === "lyra") {
    const n = event === "kael" ? 1 : 2;
    if (
      x[event] === 0 ||
      (x[event] === 1 && x.port === n) ||
      (!x.partner && x[event] === 2 && x.port === 0)
    )
      x[event]++;
    else if (!x.partner && x[event] === 3 && x.port === 1) x.partner = n;
    else return g;
  } else return g;
  if (!validLife(x)) return g;
  const next = { ...g, life: x, hp };
  if (event === "begin") next.expectingSince = now(g);
  return advance(next, event === "ritual" ? 360 : 15);
}
