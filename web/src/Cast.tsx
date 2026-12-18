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
export function Face({
  name,
  mood,
  visitor,
}: {
  name: string;
  mood: number;
  visitor?: string;
}) {
  const n = people.get(name) ?? (visitor ? { race: visitor, sex: "m" } : null);
  const special = ["Ranu", "Mira", "Varos", "Ilya"].indexOf(name);
  if (special >= 0)
    return (
      <div
        aria-hidden
        className={"portrait unique" + Math.floor(special / 2)}
        style={{
          backgroundSize: "400% 400%",
          backgroundPosition:
            ((mood % 4) * 100) / 3 +
            "% " +
            ((Math.floor(mood / 4) + 2 * (special % 2)) * 100) / 3 +
            "%",
        }}
      />
    );
  if (!n) return null;
  if (name === "Lyra" || name === "Kael")
    return portrait(name === "Lyra" ? 2 : 1, mood);
  const cell = portraitCell(
    races.indexOf(n.race),
    n.sex === "m" ? "m" : "f",
    mood,
  );
  if (!cell) return null;
  const index = residents.findIndex((x) => x.name === name);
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
      visitor={world?.visitors?.find((v) => v.name === name)?.race}
      name={name}
      mood={trust < 0 ? 2 : trust >= 25 ? 6 : trust > 0 ? 1 : 0}
    />
  );
}
export function Cast({
  l,
  world,
  talk,
  order,
  canGift,
  hero,
}: {
  l: number;
  world?: World;
  canGift?: boolean;
  hero?: import("./game").Game;
  order?: (command: string) => void;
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
  const life = world?.world.life;
  const speech = life?.speech;
  const joined = life?.party?.includes(name);
  return (
    <>
      {world?.session && speech && (
        <article className="companionLine">
          <Face
            name={speech.name}
            mood={(life?.squad?.[speech.name]?.hp ?? 20) <= 10 ? 5 : 0}
          />
          <b>{speech.name}</b>
          <p>{speech.text}</p>
          <button
            disabled={!talk}
            onClick={() =>
              talk?.(t("Aku menjawab ", "I reply to ") + speech.name + ", ")
            }
          >
            {t("Balas", "Reply")}
          </button>
        </article>
      )}
      {world?.session && (
        <details className="residents alive">
          <summary>
            {t("Rombongan & kabar", "Party & news")} ·{" "}
            {life?.party?.length || 0}/3
          </summary>
          <p>
            {life?.party?.join(" · ") ||
              t(
                "Ajak rekan dari daftar Penduduk.",
                "Invite companions from Residents.",
              )}
          </p>
          {!!life?.chest && (
            <button
              disabled={!order || !life.party?.length}
              onClick={() => order?.("/bagi")}
            >
              {t("Bagi jarahan", "Share loot")} · {life.chest}{" "}
              {t("emas", "gold")}
            </button>
          )}
          {Object.entries(life?.absent ?? {}).map(([who, tick]) => (
            <p key={who}>
              {who} · {t("Kembali mulai giliran ", "Returns from turn ")}
              {tick} {t("jika reputasi penjaga ≥ 0", "if watch ≥ 0")}
            </p>
          ))}
          {Object.entries(life?.partners ?? {})
            .filter(([a, b]) => a < b)
            .map(([a, b]) => (
              <p key={a}>
                ♡ {a} · {b}
              </p>
            ))}
          {Object.entries(life?.squad ?? {}).map(([who, c]) => {
            const dead = c.soul !== "alive";
            if (!dead && !life?.party?.includes(who)) return null;
            return (
              <section key={who} className="squadCard">
                <Face name={who} mood={c.hp * 2 <= c.max ? 5 : 0} />
                <strong>
                  {who} · HP {c.hp}/{c.max} · AC {c.ac}
                </strong>
                {!!life?.dissent?.[who] && (
                  <small>
                    {t(
                      "Keberatan terhadap serangan penjaga",
                      "Objections to attacking guards",
                    )}{" "}
                    · {life.dissent[who]}
                  </small>
                )}
                <progress max={c.max} value={c.hp} />
                <small>
                  {c.weapon} · {c.armor} · {c.offhand} · {c.charm} · {c.skill} ·{" "}
                  {c.order}
                </small>
                <small>
                  {Object.entries(c.pack)
                    .map(([item, count]) => item + " × " + count)
                    .join(" · ")}
                </small>
                {!dead && canGift && (
                  <button
                    disabled={!order}
                    onClick={() => order?.("/hadiah " + who)}
                  >
                    {t("Hadiahkan ramuan saya", "Gift my healing potion")}
                  </button>
                )}
                {!dead &&
                  life?.party
                    ?.filter((n) => n !== who)
                    .map((peer) => (
                      <details key={peer}>
                        <summary>
                          {t("Tukar / beri ke ", "Trade / gift to ")}
                          {peer}
                        </summary>
                        {[
                          "senjata",
                          "zirah",
                          "pendamping",
                          "aksesori",
                          "Perban",
                          "Ramuan",
                          "Emas",
                        ].map((item, i) => (
                          <button
                            key={item}
                            disabled={!order || (i >= 4 && !c.pack[item])}
                            onClick={() =>
                              order?.(
                                (i < 4 ? "/tukar " : "/beri ") +
                                  who +
                                  " " +
                                  peer +
                                  " " +
                                  item,
                              )
                            }
                          >
                            {
                              (l
                                ? [
                                    "Swap weapons",
                                    "Swap armor",
                                    "Swap off-hand",
                                    "Swap accessory",
                                    "Give bandage",
                                    "Give potion",
                                    "Give 1 gold",
                                  ]
                                : [
                                    "Tukar senjata",
                                    "Tukar zirah",
                                    "Tukar tangan kiri",
                                    "Tukar aksesori",
                                    "Beri perban",
                                    "Beri ramuan",
                                    "Beri 1 emas",
                                  ])[i]
                            }
                          </button>
                        ))}
                      </details>
                    ))}
                {dead ? (
                  c.soul === "fallen" ? (
                    <button
                      disabled={!order}
                      onClick={() => order?.("/ritual " + who)}
                    >
                      {t("Ritual kebangkitan", "Resurrection ritual")}
                    </button>
                  ) : (
                    <small>
                      {t("Jiwa hancur selamanya", "Soul permanently destroyed")}
                    </small>
                  )
                ) : (
                  <div>
                    {["auto", "jaga", "habisi"].map((mode, i) => (
                      <button
                        key={mode}
                        disabled={!order || c.order === mode}
                        onClick={() => order?.("/perintah " + who + " " + mode)}
                      >
                        {
                          (l
                            ? ["Auto", "Guard", "Finish off"]
                            : ["Mandiri", "Jaga", "Habisi"])[i]
                        }
                      </button>
                    ))}
                    <button
                      disabled={!order || !c.pack.Ramuan || c.hp === c.max}
                      onClick={() => order?.("/rawat " + who)}
                    >
                      {t("Minum ramuan", "Drink potion")}
                    </button>
                  </div>
                )}
                <small>
                  {t(
                    "Siapkan perintah di luar combat, lalu kirim aksi.",
                    "Prepare an order outside combat, then send it.",
                  )}
                </small>
              </section>
            );
          })}
          {life?.log?.map((line, i) => (
            <p key={i}>{line}</p>
          ))}
          {!!life?.bonds?.length && (
            <details>
              <summary>
                {t("Hubungan", "Bonds")} ({life.bonds.length})
              </summary>
              {life.bonds.map((b) => (
                <p key={b.a + ":" + b.b}>
                  {b.a} · {b.b} — {b.mood} ({b.score})
                </p>
              ))}
            </details>
          )}
          {world.visitors?.map((v) => (
            <article key={v.name}>
              <Chat name={v.name} visitor={v} hero={hero} l={l} talk={talk} />
              <strong>{v.name}</strong>
              <small>
                {v.role} · {v.trait} · {v.goal}
              </small>
              <button
                disabled={!talk}
                onClick={() =>
                  talk?.(t("Aku menyapa ", "I greet ") + v.name + ".")
                }
              >
                {t("Sapa ", "Greet ")}
                {v.name}
              </button>
            </article>
          ))}
        </details>
      )}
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
            <Chat
              key={name}
              l={l}
              name={name}
              hero={hero}
              trust={known?.disposition}
              talk={talk}
            />
            <small>
              {active.role} · {active.race} · {active.age} {t("tahun", "years")}{" "}
              · {active.trait}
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
            {life?.milestones?.[name]?.map((note) => (
              <p key={note}>✦ {note}</p>
            ))}
            {known && (
              <p>
                {t("Sikap", "Disposition")} {known.disposition} ·{" "}
                {known.memory || "—"}
              </p>
            )}
            {active.group === "Rekan" && world?.available?.includes(name) && (
              <>
                <button
                  disabled={!order || life?.exiles?.includes(name)}
                  onClick={() =>
                    order?.((joined ? "/pisah " : "/ajak ") + name)
                  }
                >
                  {joined
                    ? t("Pisah jalan", "Part ways")
                    : t("Ajak bergabung", "Invite")}
                </button>
                <small>
                  {life?.exiles?.includes(name)
                    ? t("Ikatan putus", "Bond broken")
                    : t(
                        "Kosongkan draf dan akhiri pertarungan. Kirim perintah untuk memakai satu giliran.",
                        "Clear draft and finish combat. Send command to use one turn.",
                      )}
                </small>
              </>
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
    </>
  );
}

import histories from "../../internal/cast/voices.json";
const visitorStories: Record<string, string[]> = {
  Pelaut: [
    "Kapal pertamaku pulang tanpa awak. Aku mencari orang yang berani mengikuti jalurnya.",
    "My first ship returned without a crew. I need someone brave enough to follow its course.",
  ],
  Pengungsi: [
    "Ombak mengambil rumahku. Masih ada tempat di dermaga untuk keluargaku?",
    "The waves took my home. Is there room at the docks for my family?",
  ],
  "Pemburu hadiah": [
    "Dulu aku diburu atas kesalahan orang lain. Sekarang aku memeriksa sendiri setiap laporan.",
    "I was hunted for someone else’s crime. Now I check every report myself.",
  ],
  "Utusan desa": [
    "Desaku pernah selamat berkat satu karung gandum. Sekarang giliranku mengantar bantuan.",
    "One sack of grain saved my village. Now it’s my turn to carry aid.",
  ],
};
export function Chat({
  name,
  l,
  visitor,
  hero,
  trust = 0,
  talk,
}: {
  name: string;
  l: number;
  visitor?: { role: string; race: string; goal: string };
  hero?: import("./game").Game;
  trust?: number;
  talk?: (line: string) => void;
}) {
  const [topic, set] = useState(0);
  const profile = people.get(name);
  const bio = (histories[name as keyof typeof histories] ??
    visitorStories[visitor?.role ?? ""])?.[l];
  if (!bio) return null;
  const t = (id: string, en: string) => (l ? en : id);
  const options = [
    t("Ceritakan masa lalumu.", "Tell me your story."),
    t("Apa yang kau cari?", "What do you seek?"),
    t("Ada orang yang kau kenal?", "Who do you know?"),
  ];
  const first = bio.split(". ")[0];
  const greeting =
    trust < 0
      ? t(
          "Aku belum lupa yang terjadi. Mau bicara soal apa?",
          "I haven’t forgotten. What do you want?",
        )
      : trust > 0
        ? t(
            "Senang kau datang lagi. Duduklah sebentar.",
            "Good to see you again. Sit a while.",
          )
        : t("Panggil aku ", "Call me ") +
          name +
          ". " +
          (first === bio
            ? t("Punya waktu untuk satu cerita?", "Time for a story?")
            : first + ".");
  const line = [
    greeting,
    bio,
    t("Yang kuinginkan sekarang sederhana. ", "My aim now? ") +
      (profile?.goal ?? visitor?.goal) +
      ".",
    profile
      ? t(
          "Aku " +
            profile.tie.toLowerCase() +
            " " +
            profile.peer +
            ". Kalau bertemu, sebut namaku.",
          "Ask " + profile.peer + " about our history. Tell them I sent you.",
        )
      : "",
  ][topic];
  return (
    <div className="exchange">
      {topic > 0 && (
        <div className="voice">
          {hero && portrait(0, 0, hero)}
          <p>
            <b>{hero?.name ?? t("Kamu", "You")}</b>
            {options[topic - 1]}
          </p>
        </div>
      )}
      <div className="voice" aria-live="polite">
        <Face
          name={name}
          visitor={visitor?.race}
          mood={topic === 1 ? 6 : trust < 0 ? 2 : topic ? 1 : 0}
        />
        <p>
          <b>
            {name} · {profile?.role ?? visitor?.role}
          </b>
          {line}
        </p>
      </div>
      {options.slice(0, profile ? 3 : 2).map(
        (q, i) =>
          i + 1 !== topic && (
            <button key={q} onClick={() => set(i + 1)}>
              {q}
            </button>
          ),
      )}
      {talk && topic > 0 && (
        <button
          onClick={() =>
            talk(
              t("Aku bertanya kepada ", "I ask ") +
                name +
                t(" tentang kisahnya. ", " about their story. ") +
                options[topic - 1],
            )
          }
        >
          {t("Lanjutkan percakapan", "Continue conversation")}
        </button>
      )}
    </div>
  );
}
