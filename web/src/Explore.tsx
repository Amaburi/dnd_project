import { Chat } from "./Cast";
import { locals } from "./quests";
import { Almanac } from "./Almanac";
import { crossing } from "./clock.ts";
import { Orders } from "./Orders";
import { gear } from "./quests";
import type { Game } from "./game";
import { tile } from "./Details";
import { homeLife, journey } from "./life";
import { useState } from "react";
type Props = { g: Game; l: number; change: (g: Game) => void };
const items = [
  [
    "Zirah kulit",
    "Zirah perak",
    "Jubah zamrud",
    "Jubah bintang",
    "Sepatu",
    "Cincin",
    "Kalung bulan",
    "Tas",
    "Ramuan",
    "Lentera",
    "Kompas",
    "Buku",
  ],
  [
    "Leather",
    "Plate",
    "Emerald cloak",
    "Star robe",
    "Boots",
    "Ring",
    "Moon pendant",
    "Satchel",
    "Potion",
    "Lantern",
    "Compass",
    "Book",
  ],
];
export function Gear({ g, l, change }: Props) {
  return (
    <>
      <h3>
        {l ? "Outfit" : "Busana"} · {items[l][g.outfit ?? 0]}
      </h3>
      <div className="wardrobe">
        {items[l].slice(0, 4).map((a, i) => (
          <button
            key={a}
            disabled={!g.hp}
            aria-pressed={(g.outfit ?? 0) === i}
            onClick={() => change({ ...g, outfit: i })}
          >
            {tile(i, "items")}
            {a}
            <small style={{ display: "block" }}>{gear[l][i]}</small>
          </button>
        ))}
      </div>
      <small>
        {l ? "Active" : "Aktif"} · {gear[l][g.outfit ?? 0]}
      </small>
      <div className="wardrobe">
        {items[l].map((a, i) =>
          i >= 4 && i !== 8 && (g.loot ?? 0) & (1 << i) ? (
            <div key={a}>
              {tile(i, "items")}
              {a}
            </div>
          ) : null,
        )}
      </div>
    </>
  );
}
export function Explore({ g, l, change }: Props) {
  const x = g.life ?? { ...homeLife(), ...g.trip },
    [i, set] = useState(x.port),
    here = i === x.port;
  const places = l
    ? ["Dungeon", "Castle", "Tavern", "Forest"]
    : ["Ruang bawah tanah", "Istana", "Kedai", "Hutan"];
  const art = [0, 2, 1, 3][i],
    loot = g.loot ?? 0,
    found = !!(loot & (1 << (4 + i))),
    extra = [9, 11, 10, 9][i];
  return (
    <section className="council">
      <Almanac g={g} l={l} change={change} />
      <div className="panorama">
        <div className={"vista interiors port" + art} />
        <strong>{places[i]}</strong>
      </div>
      <div className="routes">
        {places.map((a, j) => (
          <button key={a} aria-pressed={i === j} onClick={() => set(j)}>
            {a}
          </button>
        ))}
      </div>
      {!here ? (
        <button onClick={() => change(journey(g, "port" + i))}>
          {l ? "Travel" : "Berangkat"} · {crossing(g, i, l)}
        </button>
      ) : (
        <article>
          <Chat
            key={i}
            name={locals[i]}
            l={l}
            hero={g}
            trust={g.ledger?.trust[i]}
          />
          {!g.ledger?.history.some((h) => h.from === i || h.to === i) && (
            <p>
              {found
                ? l
                  ? "I remember you. Keep what I gave you close."
                  : "Aku ingat kau. Jaga baik-baik pemberianku."
                : (l
                    ? [
                        "The tide comes up through the floor. Take these before the next bell.",
                        "Read the old laws. Even a crown has limits.",
                        "The compass points to what you miss most.",
                        "Follow the moths when the moon fades.",
                      ]
                    : [
                        "Air pasang merembes di sela batu. Ambil ini sebelum lonceng berbunyi.",
                        "Baca hukum lama itu. Bahkan mahkota punya batas.",
                        "Kompas itu menunjuk pada hal yang paling kau rindukan.",
                        "Ikuti ngengat saat cahaya bulan memudar.",
                      ])[i]}
            </p>
          )}
          <Orders
            g={g}
            l={l}
            change={(next) => {
              set(next.life?.port ?? next.trip?.port ?? 0);
              change(next);
            }}
          />
          {!found && (
            <button
              onClick={() =>
                change({ ...g, loot: loot | (1 << (4 + i)) | (1 << extra) })
              }
            >
              {l ? "Take" : "Ambil"} · {items[l][4 + i]} + {items[l][extra]}
            </button>
          )}
        </article>
      )}
    </section>
  );
}
