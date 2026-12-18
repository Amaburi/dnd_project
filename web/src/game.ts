import { advance, DAY, now } from "./clock.ts";
import { validMirror, type snapshot } from "./mirror.ts";
import { homeLife, validLife, type Life } from "./life.ts";
export const names = ["Nara", "Kael", "Lyra", "Sera"];
import { catalog } from "./catalog.ts";
export const classes = Object.keys(catalog.roles);
export const races = Object.keys(catalog.races);
export function variants(race: string): string[] {
  return catalog.races[race as keyof typeof catalog.races];
}
export const specialty = [0, 1, 2, 1, 2, 2, 0, 1, 0, 1, 2, 0];
export function talent(i: number) {
  return catalog.roles[classes[i] as keyof typeof catalog.roles];
}
export const scenes = {
  shore: [
    3,
    "Lonceng menara berbunyi tiga kali. Kunci di tanganmu ikut bergetar. Dari balik pintu, seseorang mengetuk balik.",
    "Three bells ring. The key trembles in your palm. Behind the door, someone knocks back.",
  ],
  look: [
    -1,
    "Jejak kaki basah mengarah ke laut. Tak ada satu pun yang menuju kemari.",
    "Wet footprints lead out to sea. None lead back.",
  ],
  key: [
    0,
    "Ada tiga takik di kunci ini. Bagaimana kalau kita putar seirama lonceng?",
    "Three notches on this key. What if we turn it in time with the bell?",
  ],
  hint: [
    2,
    "Dengar baik-baik. Nada terakhir itu gema. Putar dua kali saja.",
    "Listen. The last note is an echo. Turn it just twice.",
  ],
  open: [
    3,
    "Kunci berputar tanpa suara. Air di tangga menjelma sosok tinggi. Dua mata hijau menatapmu.",
    "The lock turns silently. Water rises into a towering figure on the stairs. Two green eyes meet yours.",
  ],
  forced: [
    1,
    "Pintunya terbuka, tapi kau kena semburan air! Awas, Penjaga Pasang bangkit!",
    "The door is open, but the surge caught you! Watch out, the Tidekeeper rises!",
  ],
  hit: [
    3,
    "Satu simpul cahaya padam. Penjaga membalas dengan gelombang air asin.",
    "One knot of light goes dark. The guardian answers with a wave of brine.",
  ],
  miss: [
    3,
    "Penjaga menepis sihirmu. Gelombang menghantam tangga.",
    "The guardian deflects your magic. A wave breaks against the steps.",
  ],
  win: [
    1,
    "Lihat! Sesosok anak muncul dari balik pintu. Dia yang mengetuk tadi.",
    "Look! A child just stepped out from behind the door. That was our mysterious visitor.",
  ],
  peace: [
    2,
    "Dia ingat lagu ini. Dengar, ada suara anak kecil ikut bernyanyi di balik pintu.",
    "It remembers this song. Listen, a child behind the door is singing along.",
  ],
  escape: [
    3,
    "Ombak menyeretmu ke pantai. Kael membawamu ke kemah. Lonceng itu masih berbunyi.",
    "The sea sweeps you ashore. Kael carries you to camp. The bell is still ringing.",
  ],
  camp: [
    -1,
    "Api menyala di bawah pohon tua. Dari sini, cahaya menara tampak setenang bintang.",
    "A fire burns beneath the old tree. From here the beacon looks as still as a star.",
  ],
  talk: [
    1,
    "Dulu aku menghitung kapal dari tebing ini. Malam ini aku cuma ingin memastikan kita semua pulang.",
    "I used to count ships from this cliff. Tonight I just want all of us to get home.",
  ],
  end: [
    3,
    "Saat fajar, anak itu pulang bersama nelayan. Di tempat kuncimu tersisa sebutir mutiara hangat.",
    "At dawn the child sails home with the fishers. A warm pearl lies where your key once was.",
  ],
} as const;
export type Scene = keyof typeof scenes;
export const actions = {
  look: [
    "Amati pantai",
    "Search shore",
    /lihat|amati|pantai|shore|look|search/,
  ],
  key: ["Periksa kunci", "Inspect key", /kunci|periksa|key|inspect/],
  hint: ["Tanya Lyra", "Ask Lyra", /lyra|dengar|listen/],
  door: ["Buka pintu", "Open door", /putar|pintu|buka|open|door|turn|naik/],
  strike: ["Urai sihir", "Unweave", /urai|serang|sihir|attack|magic|strike/],
  song: ["Nyanyikan lagu", "Sing", /lagu|nyanyi|sing|song/],
  camp: ["Ke kemah", "Make camp", /camp|kemah/],
  talk: ["Bicara dengan Kael", "Talk to Kael", /kael|talk|bicara/],
  rest: ["Istirahat", "Rest", /rest|tidur|istirahat/],
} as const;
export type Action = keyof typeof actions;
import { validRealm, type Realm } from "./realm.ts";
import { validLedger, type Ledger } from "./quests.ts";
import { validTides, type Tides } from "./tides.ts";
import { validCamp, type Camp } from "./camp.ts";
export type Game = {
  bargain?: { day: number; port: number; discount: boolean };
  minutes?: number;
  expectingSince?: number;
  unified?: boolean;
  trip?: { port: number; season: number };
  camp?: Camp;
  tides?: Tides;
  ledger?: Ledger;
  live?: {
    campaign: string;
    actor: string;
    state?: ReturnType<typeof snapshot>;
  };
  notes?: string[];
  sex?: "f" | "m";
  realm?: Realm;
  outfit?: number;
  loot?: number;
  life?: Life;
  mode?: "custom" | "nara" | "race" | "class";
  faces?: string[];
  scene: Scene;
  name: string;
  role: number;
  race: string;
  variant: string;
  background: string;
  potions: number;
  hp: number;
  foe: number;
  heard: boolean;
  history: {
    scene: Scene;
    action?: Action;
    roll?: number;
    bonus?: number;
    dc?: number;
  }[];
};
export function start(name: string, role: number): Game {
  return {
    scene: "shore",
    name: name.trim() || "Nara",
    role,
    race: "Human",
    variant: "Standard",
    background: "Sailor",
    potions: 2,
    hp: 12,
    foe: 8,
    heard: false,
    history: [{ scene: "shore" }],
  };
}
export const fighting = (s: Scene) =>
  ["open", "forced", "hit", "miss"].includes(s);
export const atCamp = (s: Scene) =>
  ["escape", "camp", "talk", "end"].includes(s);
export function options(g: Game): Action[] {
  if (g.scene === "end") return [];
  if (fighting(g.scene)) return ["strike", "song"];
  if (atCamp(g.scene)) return g.scene === "camp" ? ["talk", "rest"] : ["rest"];
  if (["win", "peace"].includes(g.scene)) return ["camp"];
  return (["key", "hint", "door", "look"] as Action[]).filter(
    (a) => a !== g.scene,
  );
}
export function parse(g: Game, text: string) {
  const hits = options(g).filter((a) => actions[a][2].test(text.toLowerCase()));
  return hits.length === 1 ? hits[0] : undefined;
}
export function odds(g: Game, a: Action) {
  const skill = a === "door" ? 0 : a === "song" ? 2 : 1;
  const bonus =
    ((g.outfit ?? 0) === 0 && a === "door"
      ? 1
      : (g.outfit === 2 && a === "song") || (g.outfit === 3 && a === "strike")
        ? 2
        : 0) +
    (specialty[g.role] === skill ? 5 : 2) +
    (a === "door" && g.heard ? 3 : 0);
  const dc = a === "door" ? 12 : a === "song" && !g.heard ? 16 : 10;
  return {
    bonus,
    dc,
    chance: Math.min(100, Math.max(0, (21 + bonus - dc) * 5)),
  };
}
export function step(
  g: Game,
  a: Action,
  d20 = () => Math.floor(Math.random() * 20) + 1,
): Game {
  if (!options(g).includes(a)) return g;
  const t = { ...g };
  let roll: number | undefined,
    bonus: number | undefined,
    dc: number | undefined;
  function check() {
    roll = d20();
    ({ dc, bonus } = odds(g, a));
    return roll + bonus >= dc;
  }
  switch (a) {
    case "hint":
      t.heard = true;
      t.scene = "hint";
      break;
    case "door":
      t.scene = check() ? "open" : "forced";
      if (t.scene === "forced") t.hp -= 2;
      break;
    case "strike":
    case "song": {
      const ok = check();
      if (ok) t.foe = a === "song" ? 0 : t.foe - 4;
      if (!t.foe) t.scene = a === "song" ? "peace" : "win";
      else {
        t.hp = Math.max(0, t.hp - (g.outfit === 1 ? 2 : 3));
        t.scene = t.hp === 0 ? "escape" : ok ? "hit" : "miss";
      }
      break;
    }
    case "rest":
      t.hp = 12;
      t.scene = t.foe ? "shore" : "end";
      t.foe = t.foe ? 8 : 0;
      break;
    default:
      t.scene = a;
  }
  if (t.scene === "end" && t.trip) {
    t.life = { ...homeLife(), ...t.trip };
    delete t.trip;
  }
  t.history = [
    ...g.history,
    { scene: t.scene, action: a, roll, bonus, dc },
  ].slice(-100);
  return advance(
    t,
    a === "rest"
      ? 480
      : a === "camp"
        ? 60
        : a === "talk" || a === "hint"
          ? 10
          : a === "strike" || a === "song"
            ? 1
            : 5,
  );
}
export function read(slot: string): Game | null {
  let invalid = false;
  for (const version of [9, "backup", 8, 7, 6, 5, 4, 3, 2, 1]) {
    const raw = localStorage.getItem("ashwoven." + version + "." + slot);
    if (raw === null) continue;
    try {
      return decode(raw);
    } catch {
      invalid = true;
    }
  }
  if (invalid) throw Error("Invalid save");
  return null;
}
export function writeSave(g: Game, slot: string) {
  const key = "ashwoven.9." + slot,
    backup = "ashwoven.backup." + slot,
    raw = JSON.stringify(g);
  decode(raw);
  const old = localStorage.getItem(key);
  if (old === raw) return;
  if (old) {
    try {
      decode(old);
      localStorage.setItem(backup, old);
    } catch {
      /* Invalid or too large. Keep the current backup. */
    }
  }
  try {
    localStorage.setItem(key, raw);
  } catch (e) {
    if (!(e instanceof DOMException && e.name === "QuotaExceededError" && old))
      throw e;
    decode(old);
    localStorage.removeItem(backup);
    localStorage.setItem(key, raw);
  }
}
export function heal(g: Game): Game {
  if (g.hp <= 0 || g.hp >= 12 || g.potions <= 0) return g;
  return { ...g, hp: Math.min(12, g.hp + 5), potions: g.potions - 1 };
}
export function decode(raw: string): Game {
  if (raw.length > 1300000) throw Error();
  const g = JSON.parse(raw);
  if (g && g.race === undefined)
    Object.assign(g, {
      race: "Human",
      variant: "Standard",
      background: "Sailor",
      potions: 2,
    });
  if (
    !g ||
    (g.minutes !== undefined &&
      (!Number.isSafeInteger(g.minutes) ||
        g.minutes < 0 ||
        g.minutes >= 999999 * DAY)) ||
    (g.expectingSince !== undefined &&
      (!Number.isSafeInteger(g.expectingSince) ||
        g.expectingSince > now(g) ||
        g.expectingSince < -90 * DAY ||
        ![2, 3].includes(g.life?.family))) ||
    (g.unified !== undefined && typeof g.unified !== "boolean") ||
    (g.mode !== undefined &&
      !["race", "class", "custom", "nara"].includes(g.mode)) ||
    ((g.mode === "custom" || g.faces !== undefined) &&
      (!Array.isArray(g.faces) ||
        g.faces.length !== 8 ||
        !g.faces.every(
          (f: unknown) =>
            typeof f === "string" &&
            f.length <= 140000 &&
            /^data:image\/(webp|png);base64,[a-zA-Z0-9+/]+=*$/.test(f),
        ))) ||
    (g.life !== undefined &&
      (g.scene !== "end" ||
        !validLife(g.life) ||
        !!g.life.soul !== (g.hp === 0))) ||
    (g.sex !== undefined && !["f", "m"].includes(g.sex)) ||
    (g.bargain !== undefined &&
      (!g.bargain ||
        !Number.isSafeInteger(g.bargain.day) ||
        g.bargain.day < 1 ||
        g.bargain.day > 999999 ||
        ![0, 1, 2, 3].includes(g.bargain.port) ||
        typeof g.bargain.discount !== "boolean")) ||
    (g.camp !== undefined &&
      ((!g.unified && g.scene !== "end") || !validCamp(g.camp))) ||
    (g.tides !== undefined && !validTides(g.tides, g)) ||
    (g.trip !== undefined &&
      (!g.unified ||
        g.scene === "end" ||
        !g.trip ||
        !validLife({
          ...homeLife(),
          port: g.trip.port,
          season: g.trip.season,
        }))) ||
    (g.ledger !== undefined &&
      ((!g.unified && g.scene !== "end") || !validLedger(g.ledger))) ||
    (g.live !== undefined &&
      (!g.live ||
        (g.live.state !== undefined &&
          (!g.live.state ||
            g.live.state.actor !== g.live.actor ||
            g.live.state.campaign !== g.live.campaign ||
            !validMirror(g.live.state))) ||
        ![g.live.actor, g.live.campaign].every(
          (x) => typeof x === "string" && /^[a-f0-9]{24}$/.test(x),
        ))) ||
    (g.notes !== undefined &&
      (!Array.isArray(g.notes) ||
        g.notes.length > 8 ||
        !g.notes.every(
          (v: unknown) => typeof v === "string" && v.length <= 1600,
        ))) ||
    (g.outfit !== undefined && ![0, 1, 2, 3].includes(g.outfit)) ||
    (g.loot !== undefined &&
      (!Number.isInteger(g.loot) ||
        g.loot < 0 ||
        g.loot > 4095 ||
        g.scene !== "end")) ||
    (g.realm !== undefined && (g.scene !== "end" || !validRealm(g.realm))) ||
    !Object.hasOwn(scenes, g.scene) ||
    !Array.isArray(g.history) ||
    !g.history.length ||
    !Number.isInteger(g.hp) ||
    g.hp < 0 ||
    g.hp > 12 ||
    ![0, 4, 8].includes(g.foe) ||
    typeof g.heard !== "boolean" ||
    typeof g.name !== "string" ||
    g.name.length > 18 ||
    !g.name.trim() ||
    g.history.length > 100 ||
    !Number.isInteger(g.role) ||
    !classes[g.role] ||
    !races.includes(g.race) ||
    !(variants(g.race).length
      ? variants(g.race).includes(g.variant)
      : g.variant === "") ||
    !catalog.backgrounds.includes(g.background) ||
    ![0, 1, 2].includes(g.potions) ||
    typeof g.scene !== "string" ||
    g.history.at(-1)?.scene !== g.scene ||
    !g.history.every(
      (h: any) =>
        h &&
        (h.roll === undefined ||
          (Number.isInteger(h.roll) &&
            h.roll >= 1 &&
            h.roll <= 20 &&
            Number.isInteger(h.bonus) &&
            Number.isInteger(h.dc))) &&
        typeof h.scene === "string" &&
        Object.hasOwn(scenes, h.scene) &&
        (h.action === undefined ||
          (typeof h.action === "string" && Object.hasOwn(actions, h.action))),
    )
  )
    throw Error("Invalid save");
  return g;
}
