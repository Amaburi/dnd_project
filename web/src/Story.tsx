import { Almanac } from "./Almanac";
import { clock, crossing } from "./clock.ts";
import { Route } from "./Hub";
import { useState, type ReactNode } from "react";
import { homeLife, journey, type Life } from "./life";
import { names, type Game } from "./game";
import { Heart, Ship, Flame, Orbit } from "lucide-react";
export const ports = (l: number) => [
  l ? "Tide Tower" : "Menara Pasang",
  "Aruna",
  "Velis",
  "Namar",
];
export function lifeText(x: Life, l: number) {
  return (
    l
      ? [
          "The beacon shines above the old camp.",
          "Aruna’s bells call lovers to the courtyard.",
          "Salt ships return under a canopy of gulls.",
          "Beyond the pearl stalls, the Veil whispers your name.",
          "Your soul drifts above the dunes. A silver thread still leads home.",
          "The thread is gone. Your name lives on in the camp songs.",
        ]
      : [
          "Cahaya menara jatuh tepat di perapian lama.",
          "Lonceng Aruna memanggil para kekasih ke pelataran.",
          "Kapal garam pulang diiringi riuh camar.",
          "Di balik kios mutiara, Tirai membisikkan namamu.",
          "Jiwamu melayang di atas pasir. Seutas benang perak masih mengarah pulang.",
          "Benang itu putus. Namamu tinggal dalam lagu di perkemahan.",
        ]
  )[x.soul ? 3 + x.soul : x.port];
}
export function Story({
  g,
  l,
  change,
  map,
  face,
}: {
  g: Game;
  l: number;
  change: (v: Game) => void;
  map: boolean;
  face: (i: number, m: number, g?: Game) => ReactNode;
}) {
  const x = g.life ?? homeLife(),
    t = (a: string, b: string) => (l ? b : a);
  const [view, V] = useState(map ? 0 : x.partner ? 3 : 1),
    [dest, D] = useState(x.port),
    [origin, O] = useState(x.port);
  const points = [
      [51, 53],
      [21, 30],
      [81, 30],
      [54, 81],
    ],
    p = ports(l);
  const run = (e: string) => {
    const next = journey(g, e);
    if (next !== g) {
      change(next);
      if (next.life?.partner !== x.partner) V(3);
    }
  };
  const n = view === 2 ? 2 : 1,
    key = n === 1 ? "kael" : "lyra",
    level = x[key];
  const lines = l
    ? [
        n === 1
          ? "I left a letter in Aruna. Will you come with me?"
          : "My sister sails from Velis. Help me say goodbye?",
        n === 1
          ? "I finally sent it. Sit with me at the tower tonight?"
          : "She waved until the fog took her. Meet me by the beacon?",
        "I saved you the seat next to mine. I hope you know why.",
        "If you ask me under the bells of Aruna, my answer is yes.",
      ]
    : [
        n === 1
          ? "Ada surat yang kutinggalkan di Aruna. Mau menemaniku?"
          : "Adikku berlayar dari Velis. Temani aku melepasnya?",
        n === 1
          ? "Suratnya sudah kukirim. Nanti malam kita duduk di bawah menara, ya?"
          : "Dia melambai sampai ditelan kabut. Temui aku di dekat menara, ya?",
        "Tempat di sebelahku sengaja kukosongkan. Kurasa kau tahu kenapa.",
        "Kalau kau melamarku di bawah lonceng Aruna, jawabanku iya.",
      ];
  const target = [n, n, 0, 1][level];
  const btn = (id: string, label: string) => (
    <button onClick={() => run(id)}>{label}</button>
  );
  const node = (i: number) => (
    <div>
      {face(i, 6, g)}
      <strong>{i ? names[i] : g.name}</strong>
    </div>
  );
  return (
    <section className="legacy">
      <small>
        {clock(g, l).text} · {p[x.port]}
      </small>
      {x.soul ? (
        <article>
          <Orbit size={48} />
          <p>{lifeText(x, l)}</p>
          {x.soul === 1 && (
            <>
              {btn(
                "ritual",
                t("Ritual pulang", "Return ritual") +
                  " · " +
                  (g.realm?.pact === 1 ? 4 : g.realm?.pact === 2 ? 8 : 6) +
                  " HP",
              )}
              <button
                onClick={() => {
                  if (
                    confirm(
                      t(
                        "Hancurkan jiwa secara permanen di save ini? Ritual tidak akan bisa dilakukan lagi.",
                        "Permanently destroy your soul in this save? Resurrection will be impossible.",
                      ),
                    )
                  )
                    run("sever");
                }}
              >
                {t("Putus benang selamanya", "Sever forever")}
              </button>
            </>
          )}
        </article>
      ) : (
        <>
          <nav>
            {[t("Peta", "Map"), "Kael", "Lyra", t("Keluarga", "Family")].map(
              (s, i) => (
                <button key={i} aria-pressed={view === i} onClick={() => V(i)}>
                  {s}
                </button>
              ),
            )}
          </nav>
          {view === 0 ? (
            <>
              <Almanac g={g} l={l} change={change} />
              <div className="chart">
                <svg viewBox="0 0 100 100" preserveAspectRatio="none">
                  <line
                    key={origin + "-" + dest}
                    x1={points[origin][0]}
                    y1={points[origin][1]}
                    x2={points[dest][0]}
                    y2={points[dest][1]}
                  />
                </svg>
                {p.map((s, i) => (
                  <button
                    key={i}
                    className={g.ledger?.active?.to === i ? "questPin" : ""}
                    style={{
                      left: points[i][0] + "%",
                      top: points[i][1] + "%",
                    }}
                    aria-pressed={i === dest}
                    onClick={() => {
                      O(x.port);
                      D(i);
                    }}
                  >
                    {s}
                  </button>
                ))}
              </div>
              <Route g={g} l={l} i={dest} />
              <p>{lifeText({ ...x, port: dest }, l)}</p>
              {dest !== x.port ? (
                <button onClick={() => run("port" + dest)}>
                  <Ship />
                  {t("Berlayar ke ", "Sail to ")}
                  {p[dest]} · {crossing(g, dest, l)}
                </button>
              ) : dest === 3 ? (
                <button
                  onClick={() => {
                    if (
                      confirm(
                        t(
                          "Melintasi Tirai akan membunuhmu. Jiwamu masih bisa dipanggil kembali. Lanjut?",
                          "Crossing will kill you. Your soul can still return. Continue?",
                        ),
                      )
                    )
                      run("veil");
                  }}
                >
                  {t("Lintasi Tirai · Kematian", "Cross the Veil · Death")}
                </button>
              ) : (
                <small>{t("Kamu di sini", "You are here")}</small>
              )}
            </>
          ) : view === 3 ? (
            <article>
              {!x.partner ? (
                <p>
                  {t(
                    "Bangun ikatan dengan Kael atau Lyra. Lonceng pernikahan menanti di Aruna.",
                    "Grow close to Kael or Lyra. Wedding bells await in Aruna.",
                  )}
                </p>
              ) : (
                <>
                  <div className="kin">
                    {node(0)}
                    <Heart />
                    {node(x.partner)}
                  </div>
                  <div className="branch" />
                  <h3>
                    {
                      (l
                        ? [
                            "Married",
                            "Family plans",
                            "Pregnancy · 1/2",
                            "Pregnancy · 2/2",
                            "Ari · Child",
                          ]
                        : [
                            "Menikah",
                            "Rencana keluarga",
                            "Kehamilan · 1/2",
                            "Kehamilan · 2/2",
                            "Ari · Anak",
                          ])[x.family]
                    }
                  </h3>
                  {!x.family ? (
                    btn(
                      "child",
                      t("Bicarakan masa depan", "Discuss the future"),
                    )
                  ) : x.family === 1 ? (
                    <>
                      {btn(
                        "begin",
                        t("Rencanakan kehamilan", "Plan pregnancy"),
                      )}
                      {btn("adopt", t("Adopsi Ari", "Adopt Ari"))}
                      {btn("wait", t("Tunda dulu", "Wait"))}
                    </>
                  ) : x.family < 4 ? (
                    <button onClick={() => V(0)}>
                      {t("Atur waktu di peta", "Wait on the map")}
                    </button>
                  ) : (
                    <p>
                      {t(
                        "Ari tertidur diiringi lagu laut.",
                        "Ari sleeps to a shanty.",
                      )}
                    </p>
                  )}
                </>
              )}
            </article>
          ) : (
            <article>
              <div key={n + "-" + level} className="faceSwap">
                {face(n, [0, 1, 4, 6][level])}
              </div>
              <h3>
                {names[n]} ·{" "}
                {x.partner === n
                  ? t("Pasangan", "Spouse")
                  : (l
                      ? ["Companion", "Friend", "Trusted", "In love"]
                      : ["Rekan", "Teman", "Sahabat", "Kekasih"])[level]}
              </h3>
              {g.realm?.cargo === n && (
                <small>
                  {n === 1
                    ? t(
                        "Sejak kau menyelamatkan lumbung, ayah selalu menanyakanmu.",
                        "Ever since you saved the stores, Father asks after you.",
                      )
                    : t(
                        "Adikku masih menyimpan karung gandum dari Velis.",
                        "My sister kept your grain sack from Velis.",
                      )}
                </small>
              )}
              <p aria-live="polite">
                {x.partner === n
                  ? t(
                      "Pulanglah bersamaku, ke mana pun kita pergi.",
                      "Wherever we go, come home with me.",
                    )
                  : x.partner && level >= 2
                    ? t(
                        "Kau selalu bisa mengandalkanku.",
                        "You can always count on me.",
                      )
                    : lines[
                        level === 1 && x.port !== n
                          ? 0
                          : level === 2 && x.port !== 0
                            ? 1
                            : level
                      ]}
              </p>
              {x.partner && level >= 2 ? (
                <button onClick={() => V(3)}>
                  {t("Lihat keluarga", "View family")}
                </button>
              ) : journey(g, key) !== g ? (
                btn(
                  key,
                  (l
                    ? [
                        "Promise to help",
                        "Stay by their side",
                        "Confess feelings",
                        "Propose",
                      ]
                    : [
                        "Berjanji menemani",
                        "Temani dia",
                        "Ungkapkan perasaan",
                        "Lamar",
                      ])[level],
                )
              ) : (
                <button
                  onClick={() => {
                    O(x.port);
                    D(target);
                    V(0);
                  }}
                >
                  <Flame />
                  {t("Temui di ", "Meet in ")}
                  {p[target]}
                </button>
              )}
            </article>
          )}
        </>
      )}
    </section>
  );
}
