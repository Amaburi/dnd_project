import { portraitCell } from "./portraits";
import { useState, useEffect, useRef } from "react";
import { races, classes, atCamp, type Game, type Scene } from "./game";
import { catalog } from "./catalog";
import { saves, skills } from "./proficiency";
import { faceFor } from "./realm";
export type Mode = "race" | "class" | "custom" | "nara";
export function tile(index: number, atlas = "classes") {
  return (
    <div
      aria-hidden
      className={"tile " + atlas}
      style={{
        backgroundPosition:
          ((index % 4) * 100) / 3 +
          "% " +
          (Math.floor(index / 4) * 100) / 3 +
          "%",
      }}
    />
  );
}
export function preset(g: Game, m: number) {
  if (g.mode === "race") {
    const i = races.indexOf(g.race),
      atlas = faceFor(i, g.sex);
    if (atlas === "nara") return null;
    if (!g.sex) return tile(i, atlas);
    const cell = portraitCell(i, g.sex, m);
    if (!cell) return null;
    return (
      <div
        aria-hidden
        className={"portrait bust bust" + cell.sheet}
        style={{
          backgroundSize: "400% " + cell.rows * 100 + "%",
          backgroundPosition:
            (cell.col * 100) / 3 +
            "% " +
            (cell.row * 100) / (cell.rows - 1) +
            "%",
        }}
      />
    );
  }
  if (g.mode === "class") return tile(g.role);
  if (g.mode === "custom" && g.faces?.[m])
    return <img key={m} className="custom" alt="" src={g.faces[m]} />;
  return null;
}
async function prepare(file: File) {
  if (!["image/png", "image/webp"].includes(file.type) || file.size > 4000000)
    throw Error();
  const img = await createImageBitmap(file);
  try {
    if (
      img.width > 4096 ||
      img.height > 4096 ||
      Math.min(img.width, img.height) < 64
    )
      throw Error();
    const c = document.createElement("canvas");
    c.width = c.height = 384;
    const k = 384 / Math.max(img.width, img.height);
    c.getContext("2d")!.drawImage(
      img,
      (384 - img.width * k) / 2,
      384 - img.height * k,
      img.width * k,
      img.height * k,
    );
    const uri = c.toDataURL("image/webp", 0.8);
    if (uri.length > 140000) throw Error();
    return uri;
  } finally {
    img.close();
  }
}
type Props = { g: Game; lang: 0 | 1; change: (g: Game) => void };
export function Faces({
  g,
  lang: l,
  change,
  labels,
}: Props & { labels: string[] }) {
  const [bad, B] = useState(false),
    [busy, W] = useState(false);
  const latest = useRef(g);
  latest.current = g;
  const faces = g.faces ?? Array(8).fill("");
  return (
    <section className="profiles">
      <small>{l ? "Portrait source" : "Sumber portrait"}</small>
      <div className="switches">
        {(["race", "class", "custom"] as Mode[]).map((mode, i) => (
          <button
            key={mode}
            type="button"
            aria-pressed={(g.mode ?? "nara") === mode}
            onClick={() => change({ ...g, mode })}
          >
            {
              [
                l ? "Ancestry" : "Ras",
                l ? "Class" : "Kelas",
                l ? "Upload" : "Unggah",
              ][i]
            }
          </button>
        ))}
      </div>
      {g.mode === "race" && (
        <div className="gender">
          {(["f", "m"] as const).map((sex, i) => (
            <button
              key={sex}
              type="button"
              aria-pressed={g.sex === sex}
              onClick={() => change({ ...g, sex })}
            >
              {i ? (l ? "Male" : "Laki-laki") : l ? "Female" : "Perempuan"}
            </button>
          ))}
        </div>
      )}
      {g.mode === "custom" ? (
        <>
          <small>
            {faces.filter(Boolean).length}/8 · PNG / WebP · 64–4096 px · ≤4 MB
          </small>
          <div className="slots">
            {labels.map((label, i) => (
              <label key={label}>
                {faces[i] ? <img alt="" src={faces[i]} /> : <b>＋</b>}
                {label}
                <input
                  aria-label={label}
                  type="file"
                  accept="image/png,image/webp"
                  disabled={busy}
                  onChange={async (e) => {
                    const file = e.target.files?.[0];
                    e.target.value = "";
                    if (!file) return;
                    W(true);
                    B(false);
                    try {
                      const uri = await prepare(file);
                      const next = [...faces];
                      next[i] = uri;
                      change({ ...latest.current, faces: next });
                    } catch {
                      B(true);
                    } finally {
                      W(false);
                    }
                  }}
                />
              </label>
            ))}
          </div>
          {bad && (
            <small role="alert">
              {l
                ? "Try a smaller PNG or WebP."
                : "Coba PNG atau WebP yang lebih kecil."}
            </small>
          )}
        </>
      ) : (
        <small>
          {g.mode === "class" || (g.mode === "race" && !g.sex)
            ? l
              ? "Static preset"
              : "Preset statis"
            : l
              ? "Eight expressions"
              : "Delapan ekspresi"}
        </small>
      )}
    </section>
  );
}
export function Stats({ g, l }: { g: Game; l: number }) {
  const priority = [
    "DEX",
    "STR",
    "CHA",
    "STR",
    "WIS",
    "WIS",
    "DEX",
    "STR",
    "DEX",
    "CHA",
    "CHA",
    "INT",
  ][g.role];
  const attrs = ["STR", "DEX", "CON", "INT", "WIS", "CHA"];
  const prof = saves[classes[g.role] as keyof typeof saves];
  const order = [...new Set([priority, "CON", ...prof, ...attrs])];
  const signed = (n: number) => (n >= 0 ? "+" + n : n);
  return (
    <>
      <small>{l ? "Level 1 · demo stats" : "Level 1 · atribut demo"}</small>
      <div className="attrs">
        {attrs.map((a) => {
          const score = [16, 14, 13, 12, 10, 8][order.indexOf(a)],
            mod = Math.floor((score - 10) / 2),
            ok = prof.includes(a);
          return (
            <div key={a}>
              <small>{a}</small>
              <strong>
                {score} ({signed(mod)})
              </strong>
              <br />
              Save {signed(mod + (ok ? 2 : 0))}
              {ok ? " ✦" : ""}
            </div>
          );
        })}
      </div>
      <p>
        ✦ Proficiency +2 ·{" "}
        {skills[catalog.backgrounds.indexOf(g.background)].join(" · ")}
      </p>
    </>
  );
}
export function Chart({ g, l }: { g: Game; l: number }) {
  const [i, I] = useState(0);
  const ports = [
    [
      l ? "Tide Tower" : "Menara Pasang",
      51,
      53,
      atCamp(g.scene)
        ? l
          ? "Your party is at the camp below the tower."
          : "Rombonganmu berkemah di kaki menara."
        : l
          ? "You are here. The bell marks the way."
          : "Kamu di sini. Ikuti suara lonceng.",
    ],
    [
      "Aruna",
      21,
      30,
      l
        ? "Western court · passage closed by the storm."
        : "Istana barat · jalur tertutup badai.",
    ],
    [
      "Velis",
      81,
      30,
      l
        ? "Northern port · salt ships are waiting for the tide."
        : "Pelabuhan utara · kapal garam menunggu pasang.",
    ],
    [
      "Namar",
      54,
      81,
      l
        ? "Southern oasis · a pearl market beyond the dunes."
        : "Oasis selatan · pasar mutiara di balik bukit pasir.",
    ],
  ] as const;
  return (
    <>
      <div className="chart">
        {ports.map(([title, x, y], j) => (
          <button
            key={j}
            style={{ left: x + "%", top: y + "%" }}
            aria-pressed={j === i}
            onClick={() => I(j)}
          >
            {title}
          </button>
        ))}
      </div>
      <h3>{ports[i][0]}</h3>
      <p aria-live="polite">{ports[i][3]}</p>
      <small>
        {l ? "Sail after the tower epilogue" : "Berlayar setelah epilog menara"}
      </small>
    </>
  );
}
export function Weather({ camp, on }: { camp: boolean; on: boolean }) {
  useEffect(() => {
    if (!on || !window.AudioContext) return;
    const ctx = new AudioContext(),
      src = ctx.createBufferSource(),
      filter = ctx.createBiquadFilter(),
      gain = ctx.createGain();
    const buf = ctx.createBuffer(1, ctx.sampleRate * 6, ctx.sampleRate);
    const data = buf.getChannelData(0);
    for (let i = 0; i < data.length; i++)
      data[i] =
        (Math.random() * 2 - 1) *
        (camp
          ? i % 3101 < 50
            ? 0.95
            : 0.14
          : 0.5 + 0.28 * Math.cos((i * Math.PI * 4) / data.length));
    filter.type = "lowpass";
    filter.frequency.value = camp ? 2600 : 750;
    gain.gain.value = 0.12;
    src.buffer = buf;
    src.loop = true;
    src.connect(filter).connect(gain).connect(ctx.destination);
    src.start();
    return () => {
      src.stop();
      void ctx.close();
    };
  }, [camp, on]);
  return (
    <div aria-hidden className={camp ? "embers" : "storm"}>
      <i />
    </div>
  );
}
