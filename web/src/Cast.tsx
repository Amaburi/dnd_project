import { useState } from "react";
import residents from "../../internal/cast/public.json";
import { moods, portrait } from "./Character";
import { portraitCell } from "./portraits";
import { races } from "./game";
import type { World } from "./liveApi";
import "./cast.css";

const groups = [...new Set(residents.map((n) => n.group))];
const english = [
  "Companions",
  "Nobles",
  "Trade",
  "Military",
  "Faith",
  "Outlaws",
  "Locals",
  "Supernatural",
];
const people = new Map(residents.map((n) => [n.name, n]));
export function Face({ name, mood }: { name: string; mood: number }) {
  const n = people.get(name);
  if (!n) return null;
  if (name === "Lyra" || name === "Kael")
    return portrait(name === "Lyra" ? 2 : 1, mood);
  const cell = portraitCell(
    races.indexOf(n.race),
    n.sex === "m" ? "m" : "f",
    mood,
  );
  if (!cell) return null;
  const index = residents.indexOf(n);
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
        filter:
          "hue-rotate(" +
          (((index * 13) % 39) - 19) +
          "deg) saturate(" +
          (0.82 + (index % 7) * 0.06) +
          ")",
      }}
    />
  );
}
export function Speaker({ name, world }: { name: string; world?: World }) {
  const trust = world?.npcs.find((n) => n.name === name)?.disposition ?? 0;
  return (
    <Face
      name={name}
      mood={trust < 0 ? 2 : trust >= 25 ? 6 : trust > 0 ? 1 : 0}
    />
  );
}
export function Cast({
  l,
  world,
  talk,
}: {
  l: number;
  world?: World;
  talk?: (line: string) => void;
}) {
  const [query, Q] = useState(""),
    [group, G] = useState(""),
    [name, N] = useState(""),
    [page, P] = useState(0),
    [mood, M] = useState(0);
  const filtered = residents
    .filter(
      (n) =>
        (!group || n.group === group) &&
        [n.name, n.role, n.race]
          .join(" ")
          .toLowerCase()
          .includes(query.trim().toLowerCase()),
    )
    .sort(
      (a, b) =>
        Number(b.name.toLowerCase() === query.trim().toLowerCase()) -
        Number(a.name.toLowerCase() === query.trim().toLowerCase()),
    );
  const active = people.get(name),
    known = world?.npcs.find((n) => n.name === name);
  const t = (id: string, en: string) => (l ? en : id);
  const label = (group: string) => (l ? english[groups.indexOf(group)] : group);
  function select(n: string) {
    N(n);
    M(0);
  }
  return (
    <details className="residents">
      <summary>
        {t("Penduduk", "Residents")} · Menara Pasang ({residents.length})
      </summary>
      {active ? (
        <div className="profile">
          <button onClick={() => select("")}>
            ← {t("Daftar", "Directory")}
          </button>
          <div className="cameo">
            <Face name={name} mood={mood} />
          </div>
          <h3>{name}</h3>
          <small>
            {active.role} · {active.race} · {active.age} {t("tahun", "years")} ·{" "}
            {active.trait}
          </small>
          <select
            aria-label={t("Ekspresi", "Expression")}
            value={mood}
            onChange={(e) => M(+e.target.value)}
          >
            {moods[l].map((m, i) => (
              <option key={m} value={i}>
                {m}
              </option>
            ))}
          </select>
          <p>
            {active.goal}. {active.tie}{" "}
            <button className="peer" onClick={() => select(active.peer)}>
              {active.peer} ↗
            </button>
          </p>
          {known && (
            <p>
              {t("Sikap", "Disposition")} {known.disposition} ·{" "}
              {known.memory || "—"}
            </p>
          )}
          {known?.secret ? (
            <p>✦ {known.secret}</p>
          ) : (
            <small>
              {t(
                "Rahasia terbuka mulai 3 pertemuan dan sikap +25.",
                "Secret unlocks at 3 meetings and +25 disposition.",
              )}
            </small>
          )}
          {world &&
            (world.available?.includes(name) ? (
              <button
                disabled={!talk}
                onClick={() =>
                  talk?.(
                    t(
                      "Aku bertanya kepada " +
                        name +
                        " tentang rencananya. Apa yang bisa kubantu?",
                      "I ask " + name + " about their plans. How can I help?",
                    ),
                  )
                }
              >
                {t("Siapkan dialog", "Draft dialogue")}
              </button>
            ) : (
              <small>
                {t(
                  "Tidak tersedia di sesi ini.",
                  "Unavailable in this session.",
                )}
              </small>
            ))}
        </div>
      ) : (
        <>
          <input
            type="search"
            placeholder={t(
              "Cari nama, profesi, ras",
              "Search name, role, race",
            )}
            value={query}
            onChange={(e) => {
              Q(e.target.value);
              P(0);
            }}
          />
          <select
            aria-label={t("Kelompok", "Group")}
            value={group}
            onChange={(e) => {
              G(e.target.value);
              P(0);
            }}
          >
            <option value="">{t("Semua", "All")}</option>
            {groups.map((g) => (
              <option value={g} key={g}>
                {label(g)}
              </option>
            ))}
          </select>
          <div className="residentsGrid">
            {filtered.slice(page * 6, page * 6 + 6).map((n) => (
              <button key={n.name} onClick={() => select(n.name)}>
                <Face name={n.name} mood={0} />
                <strong>{n.name}</strong>
                <small>{n.role}</small>
              </button>
            ))}
          </div>
          <div className="turnPage">
            <button disabled={!page} onClick={() => P(page - 1)}>
              ←
            </button>
            {filtered.length ? 1 + page * 6 : 0}–
            {Math.min(page * 6 + 6, filtered.length)} / {filtered.length}
            <button
              disabled={page * 6 + 6 >= filtered.length}
              onClick={() => P(page + 1)}
            >
              →
            </button>
          </div>
        </>
      )}
    </details>
  );
}
