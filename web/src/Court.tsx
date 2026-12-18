import { Chat } from "./Cast";
import { clock, crossing } from "./clock.ts";
import { decree, emptyRealm, standing, type Realm } from "./realm";
import { journey, homeLife } from "./life";
import { tile } from "./Details";
import { ports } from "./Story";
import type { Game } from "./game";
import { Crown, Anchor, Ship } from "lucide-react";
export function Court({
  g,
  l,
  change,
}: {
  g: Game;
  l: number;
  change: (v: Game) => void;
}) {
  const t = (a: string, b: string) => (l ? b : a),
    w = g.realm ?? emptyRealm(),
    [court, fleet] = standing(w),
    x = g.life ?? homeLife();
  const goal = !w.cargo ? 2 : !w.pact ? 3 : 1;
  function choice(k: keyof Realm, i: number, label: string) {
    const next = decree(g, k, i);
    return (
      <button disabled={next === g} onClick={() => change(next)}>
        {label}
      </button>
    );
  }
  return (
    <section className="council">
      <div className="panorama">
        <div className={"vista port" + x.port} />
        <strong>
          {ports(l)[x.port]} · {clock(g, l).text}
        </strong>
      </div>
      <div className="reputation">
        <span>
          <Crown />
          {t("Istana", "Court")} {court}
        </span>
        <span>
          <Anchor />
          {t("Armada", "Fleet")} {fleet}
        </span>
      </div>
      <div aria-live="polite">
        {w.rule ? (
          <>
            <h3>
              {w.rule === 1
                ? t("Penguasa Aruna", "Sovereign of Aruna")
                : t("Republik Velis", "Republic of Velis")}
            </h3>
            <p>
              {w.rule === 1
                ? t(
                    "Mahkota kini milikmu. Setiap kapal wajib membawa upeti ke istana.",
                    "The crown is yours. Every ship now owes tribute to the palace.",
                  )
                : t(
                    "Para kapten memilihmu sebagai ketua dewan. Kapal pertama berlayar bebas pajak.",
                    "The captains elect you to the council chair. The first ship sails tax-free.",
                  )}
            </p>
          </>
        ) : (
          <>
            <h3>
              {!w.cargo
                ? t("Gandum terakhir", "The last grain")
                : !w.pact
                  ? t("Dua sumpah", "Two oaths")
                  : t("Sidang Aruna", "The Aruna assembly")}
            </h3>
            {goal !== x.port &&
            !(x.port === 3 && !w.pact) &&
            !(x.port === 2 && !w.cargo) ? (
              <>
                <p>
                  {t(
                    "Kursi penguasa kosong. Nasib teluk ditentukan oleh gandum Velis dan sumpah di Namar.",
                    "The throne lies empty. Grain in Velis and an oath in Namar decide the bay’s future.",
                  )}
                </p>
                <button onClick={() => change(journey(g, "port" + goal))}>
                  <Ship />
                  {t("Berlayar ke ", "Sail to ")}
                  {ports(l)[goal]} · {crossing(g, goal, l)}
                </button>
              </>
            ) : x.port === 2 ? (
              <>
                <p>
                  {t(
                    "Badai menenggelamkan tiga kapal. Hanya ada cukup gandum untuk satu tujuan.",
                    "Three ships sank in a storm. Only one destination can receive grain.",
                  )}
                </p>
                {choice(
                  "cargo",
                  1,
                  t(
                    "Isi lumbung istana · +2 / −1",
                    "Fill royal stores · +2 / −1",
                  ),
                )}
                {choice(
                  "cargo",
                  2,
                  t("Bagi ke dermaga · −1 / +2", "Feed the docks · −1 / +2"),
                )}
              </>
            ) : x.port === 3 ? (
              <>
                <p>
                  {t(
                    "Satu sumpah untuk selamanya. Siapa yang akan menerima persembahanmu?",
                    "One oath for life. Who will receive your offering?",
                  )}
                </p>
                {["Varos", "Ilya"].map((name) => (
                  <details key={name}>
                    <summary>
                      {t("Bicara dengan ", "Speak to ")}
                      {name}
                    </summary>
                    <Chat name={name} hero={g} l={l} />
                  </details>
                ))}
                <div className="vows">
                  <div>
                    {tile(14, "kin")}
                    {choice(
                      "pact",
                      1,
                      t("Iblis Varos · Istana +2", "Devil Varos · Court +2"),
                    )}
                    <small>
                      {t(
                        "Bayar dengan 2 HP saat ritual pulang.",
                        "Return rituals restore 2 fewer HP.",
                      )}
                    </small>
                  </div>
                  <div>
                    {tile(15, "kin")}
                    {choice(
                      "pact",
                      2,
                      t("Dewi Ilya · Armada +2", "Goddess Ilya · Fleet +2"),
                    )}
                    <small>
                      {t(
                        "Ritual pulang memulihkan 2 HP ekstra.",
                        "Return rituals restore 2 extra HP.",
                      )}
                    </small>
                  </div>
                </div>
              </>
            ) : (
              <>
                <p>
                  {t(
                    "Butuh reputasi positif dari faksi pendukung. Pilihan ini mengakhiri sidang.",
                    "Positive backing is required. Your choice closes the assembly.",
                  )}
                </p>
                {choice("rule", 1, t("Ambil mahkota", "Claim the crown"))}
                {choice("rule", 2, t("Bentuk republik", "Found a republic"))}
              </>
            )}
          </>
        )}
      </div>
      {w.pact > 0 && (
        <small>
          ✦ {t("Sumpah", "Oath")} · {w.pact === 1 ? "Varos" : "Ilya"}
        </small>
      )}
      {w.cargo > 0 && (
        <blockquote>
          <div
            className={"portrait p" + w.cargo}
            style={{
              width: 80,
              margin: "auto",
              backgroundPosition: "33.333% 0",
            }}
          />
          {w.cargo === 1
            ? t(
                "Kael · Ayahku menjaga lumbung itu. Kau memberinya kesempatan bertahan.",
                "Kael · My father guards those stores. You gave him a chance.",
              )
            : t(
                "Lyra · Adikku makan malam ini karena kau membuka palka itu.",
                "Lyra · My sister ate tonight because you opened that hatch.",
              )}
        </blockquote>
      )}
    </section>
  );
}
