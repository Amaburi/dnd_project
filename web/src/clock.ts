import type { Game } from "./game.ts";
export const DAY = 1440;
const epoch = Date.UTC(1248, 2, 1);
const names = [
  ["Semi", "Panas", "Gugur", "Dingin"],
  ["Spring", "Summer", "Autumn", "Winter"],
];
const pad = (v: number) => String(v).padStart(2, "0");
// Legacy saves used one counter step per crossing. Preserve their ordering.
export function now(g: Game) {
  return g.minutes ?? 480 + ((g.life?.season ?? g.trip?.season ?? 1) - 1) * DAY;
}
export function day(g: Game) {
  return Math.floor(now(g) / DAY) + 1;
}
export function calendar(minutes: number, l = 0) {
  const d = new Date(epoch + minutes * 60000),
    month = d.getUTCMonth(),
    year = d.getUTCFullYear();
  const season = Math.floor(((month + 10) % 12) / 3);
  const serial = (year - 1248) * 4 + season + 1 - (month < 2 ? 4 : 0);
  const h = d.getUTCHours();
  const time = pad(h) + ":" + pad(d.getUTCMinutes());
  const date = pad(d.getUTCDate()) + "/" + pad(month + 1) + "/" + year;
  const phase = h < 5 || h >= 19 ? 0 : h < 8 ? 1 : h < 16 ? 2 : 3;
  const label = names[l][season];
  return {
    serial,
    season,
    phase,
    label,
    date,
    time,
    text: time + " · " + date + " · " + label,
  };
}
export function clock(g: Game, l = 0) {
  return calendar(now(g), l);
}
export function advance(g: Game, delta: number): Game {
  if (
    !Number.isSafeInteger(delta) ||
    delta <= 0 ||
    now(g) + delta >= 999999 * DAY
  )
    return g;
  const next = { ...g, minutes: now(g) + delta };
  const life = g.life;
  if (life && (life.family === 2 || life.family === 3)) {
    const since =
      g.expectingSince ?? now(g) - (life.family === 3 ? 90 * DAY : 0);
    const age = next.minutes - since;
    next.life = {
      ...life,
      family: age >= 270 * DAY ? 4 : age >= 90 * DAY ? 3 : 2,
    };
    if (next.life.family === 4) delete next.expectingSince;
    else next.expectingSince = since;
  }
  return next;
}
export function withLive(g: Game, live: NonNullable<Game["live"]>) {
  const previous =
    g.live?.campaign === live.campaign ? g.live.state?.elapsed : undefined;
  const current = live.state?.elapsed ?? 0;
  if (previous !== undefined && current < previous) return g;
  return advance({ ...g, live }, current - (previous ?? 0));
}
const hours = [
  [0, 6, 12, 36],
  [6, 0, 8, 24],
  [12, 8, 0, 18],
  [36, 24, 18, 0],
];
export function travelMinutes(g: Game, to: number) {
  const from = g.life?.port ?? g.trip?.port ?? 0;
  const base = hours[from]?.[to];
  if (!base) return 0;
  return Math.ceil(base * [1, 0.875, 1.25, 1.5][clock(g).season] * 4) * 15;
}
export function duration(m: number, l: number) {
  return [
    [Math.floor(m / DAY), l ? "d" : "hari"],
    [Math.floor((m % DAY) / 60), l ? "h" : "jam"],
    [m % 60, l ? "min" : "menit"],
  ]
    .filter(([n]) => n)
    .map(([n, u]) => n + " " + u)
    .join(" ");
}
export function crossing(g: Game, to: number, l: number) {
  const m = travelMinutes(g, to),
    arrival = calendar(now(g) + m, l);
  return (
    duration(m, l) +
    " · " +
    (l ? "Arrive " : "Tiba ") +
    arrival.time +
    " " +
    arrival.date
  );
}
export function wait(g: Game, minutes: number) {
  if (
    !g.hp ||
    g.life?.soul ||
    g.tides?.arena ||
    !g.scene ||
    ["open", "forced", "hit", "miss"].includes(g.scene) ||
    ![60, 480, DAY, 7 * DAY, 30 * DAY].includes(minutes)
  )
    return g;
  return advance(g, minutes);
}
