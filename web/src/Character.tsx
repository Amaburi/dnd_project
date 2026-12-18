import { Face } from "./Cast";
import { Guide } from "./Origins";
import { Hub, Report } from "./Hub";
import { Explore, Gear } from "./Explore";
import { Court } from "./Court";
import { Story } from "./Story";
import { Faces, preset, tile, Stats, Chart } from "./Details";
import { useState } from "react";
import { Heart } from "lucide-react";
import {
  classes,
  races,
  variants,
  talent,
  names,
  specialty,
  heal,
  type Game,
  type Scene,
} from "./game";
import { catalog } from "./catalog";
type Props = { g: Game; lang: 0 | 1; change: (g: Game) => void };
export const moods = [
  ["Netral", "Bahagia", "Marah", "Sedih", "Malu", "Terluka", "Sayang", "Takut"],
  [
    "Neutral",
    "Happy",
    "Angry",
    "Sad",
    "Bashful",
    "Injured",
    "Affectionate",
    "Afraid",
  ],
];
const moodByScene: Partial<Record<Scene, number>> = {
  forced: 7,
  hint: 6,
  hit: 2,
  miss: 7,
  win: 1,
  peace: 1,
  escape: 3,
  talk: 6,
  end: 1,
};
export function portrait(i: number, mood = 0, g?: Game) {
  if (g && i === 0) {
    const alt = preset(g, mood);
    if (alt) return alt;
  }
  return (
    <div
      aria-hidden
      className={"portrait p" + i}
      style={{
        backgroundPosition:
          ((mood % 4) * 100) / 3 + "% " + (mood >= 4 ? 100 : 0) + "%",
      }}
    />
  );
}
export function speakerPortrait(i: number, s: Scene, g: Game) {
  return portrait(i, moodByScene[s], g);
}
function specialtyName(g: Game, l: number) {
  return [
    ["Membuka kunci", "Mengurai sihir", "Bernyanyi"],
    ["Lockpicking", "Unweaving", "Singing"],
  ][l][specialty[g.role]];
}
export function Builder({ g, lang: l, change }: Props) {
  const select = (
    label: string,
    options: string[],
    value: string,
    set: (v: string) => void,
  ) => (
    <label>
      {label}
      <select value={value} onChange={(e) => set(e.target.value)}>
        {options.map((v) => (
          <option key={v}>{v}</option>
        ))}
      </select>
    </label>
  );
  return (
    <>
      <div className="fields">
        {select(l ? "Class" : "Kelas", classes, classes[g.role], (v) =>
          change({ ...g, role: classes.indexOf(v) }),
        )}
        {select(l ? "Ancestry" : "Ras", races, g.race, (v) =>
          change({
            ...g,
            mode: g.mode === "custom" ? "custom" : "race",
            race: v,
            variant: variants(v)[0] ?? "",
          }),
        )}
        {variants(g.race).length > 0 &&
          select(l ? "Variant" : "Varian", variants(g.race), g.variant, (v) =>
            change({ ...g, variant: v }),
          )}
        {select(
          l ? "Background" : "Latar",
          catalog.backgrounds,
          g.background,
          (v) => change({ ...g, background: v }),
        )}
      </div>
      <p>
        {specialtyName(g, l)} +5 · {l ? "Others" : "Lainnya"} +2
      </p>
      <Guide g={g} l={l} />
      <Faces g={g} lang={l} labels={moods[l]} change={change} />
    </>
  );
}
export function Pack({ g, lang: l, change, tab }: Props & { tab: string }) {
  const [who, W] = useState(0),
    [mood, M] = useState(0);
  const actors = [g.name, ...names.slice(1)];
  if (tab === "haven")
    return <Hub g={g} l={l} change={change} face={portrait} />;
  if (tab === "explore") return <Explore g={g} l={l} change={change} />;
  if (tab === "realm") return <Court g={g} l={l} change={change} />;
  if (tab === "life" || (tab === "map" && g.scene === "end"))
    return (
      <Story g={g} l={l} change={change} map={tab === "map"} face={portrait} />
    );
  if (tab === "map") return <Chart g={g} l={l} />;
  if (tab === "sheet")
    return (
      <section className="sheet">
        {portrait(0, g.hp <= 4 ? 5 : 0, g)}
        <div className="item">
          {tile(g.outfit ?? 0, "items")}
          {l ? "Equipped" : "Dipakai"} ·{" "}
          {
            (l
              ? ["Leather", "Plate", "Emerald cloak", "Star robe"]
              : [
                  "Zirah kulit",
                  "Zirah perak",
                  "Jubah zamrud",
                  "Jubah bintang",
                ])[g.outfit ?? 0]
          }
        </div>
        <h3>
          {g.name} · {classes[g.role]}
        </h3>
        <p>
          {g.variant} {g.race} · {g.background}
        </p>
        <div className="item">
          <Heart />
          {g.hp}/12 HP <progress value={g.hp} max={12} />
        </div>
        <p>
          {specialtyName(g, l)} +5 · {l ? "Others" : "Lainnya"} +2
        </p>
        <small>
          {l
            ? "Class reference · Hit Die & subclasses"
            : "Referensi kelas · Hit Die & subkelas"}
        </small>
        <p>{talent(g.role)}</p>
        <Report g={g} l={l} />
        <Stats g={g} l={l} />
      </section>
    );
  if (tab === "bag")
    return (
      <section>
        <div className="item">
          {tile(8, "items")}
          {l ? "Healing potion" : "Ramuan pulih"} × {g.potions}
        </div>
        <button disabled={heal(g) === g} onClick={() => change(heal(g))}>
          {l ? "Drink" : "Minum"} · +5 HP
        </button>
        <p aria-live="polite">
          {g.hp}/12 HP ·{" "}
          {g.hp === 0
            ? l
              ? "Rest at camp"
              : "Istirahat di kemah"
            : g.hp === 12
              ? l
                ? "Full health"
                : "HP penuh"
              : g.potions
                ? l
                  ? "Ready"
                  : "Siap dipakai"
                : l
                  ? "Empty"
                  : "Habis"}
        </p>
        <div className="item">
          {g.scene === "end" ? (
            <>
              {tile(14)}
              {l ? "Warm pearl" : "Mutiara hangat"}
            </>
          ) : (
            <>
              {tile(13)}
              {l ? "Tide key" : "Kunci Pasang"}
            </>
          )}
        </div>
        <Gear g={g} l={l} change={change} />
        {g.heard && (
          <div className="item">
            {tile(15)}
            {l ? "Lyra’s melody" : "Nada Lyra"}
          </div>
        )}
      </section>
    );
  if (tab === "party")
    return (
      <section>
        <article className="member">
          {portrait(0, 0, g)}
          <div>
            {g.name} · {classes[g.role]}
            <small>HP {g.live?.state?.hp ?? g.hp + "/12"}</small>
          </div>
        </article>
        {g.live?.state?.party.length ? (
          g.live.state.party.map((n) => (
            <article key={n} className="member">
              <Face name={n} mood={0} visitor="Human" />
              {n}
            </article>
          ))
        ) : (
          <p>
            {l
              ? "You travel alone. Meet someone, earn their trust and ask them to join."
              : "Kau berjalan sendiri. Kenali seseorang, dapatkan kepercayaannya, lalu ajak dia ikut."}
          </p>
        )}
      </section>
    );
  return (
    <section className="gallery">
      <div className="fields">
        {actors.map((n, i) => (
          <button key={i} aria-pressed={who === i} onClick={() => W(i)}>
            {n}
          </button>
        ))}
      </div>
      <div className="faceSwap" key={who * 8 + mood}>
        {portrait(who, mood, g)}
      </div>
      {who === 0 && ((g.mode === "race" && !g.sex) || g.mode === "class") ? (
        <p>{l ? "Static preset" : "Preset statis"}</p>
      ) : (
        <div className="fields">
          {moods[l].map((n, i) => (
            <button key={i} aria-pressed={mood === i} onClick={() => M(i)}>
              {n}
            </button>
          ))}
        </div>
      )}
    </section>
  );
}
export function Transfer({
  g,
  lang: l,
  enter,
}: {
  g?: Game;
  lang: 0 | 1;
  enter: (g: Game) => void;
}) {
  const [bad, set] = useState(false);
  return (
    <article>
      {g && (
        <a
          download="ashwoven-save.json"
          href="#"
          onClick={(e) => {
            e.preventDefault();
            const a = document.createElement("a");
            a.href = URL.createObjectURL(
              new Blob([JSON.stringify(g)], { type: "application/json" }),
            );
            a.download = "ashwoven-save.json";
            a.click();
            setTimeout(() => URL.revokeObjectURL(a.href), 5000);
          }}
        >
          {l ? "Export JSON" : "Ekspor JSON"}
        </a>
      )}
      <label>
        {l
          ? "Import JSON · replaces autosave"
          : "Impor JSON · mengganti autosave"}
        <input
          type="file"
          accept=".json"
          onChange={async (e) => {
            const file = e.target.files?.[0];
            if (!file) return;
            try {
              if (file.size > 1300000) throw Error();
              const value = decode(await file.text());
              if (
                confirm(
                  (l
                    ? "Load and replace autosave? "
                    : "Muat dan ganti autosave? ") + value.name,
                )
              )
                enter(value);
            } catch {
              set(true);
            }
          }}
        />
      </label>
      {bad && <small>{l ? "Invalid save" : "Save tidak valid"}</small>}
    </article>
  );
}
import { decode } from "./game";
