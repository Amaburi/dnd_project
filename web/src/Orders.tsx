import { task, fresh, locals, bonus, offer, parcels, reward } from "./quests";
import type { Game } from "./game";
import { homeLife, journey } from "./life";
import { Die } from "./Die";
import { Coins, ScrollText } from "lucide-react";
export function Orders({
  g,
  l,
  change,
}: {
  g: Game;
  l: number;
  change: (v: Game) => void;
}) {
  const t = (id: string, en: string) => (l ? en : id),
    q = g.ledger ?? fresh(),
    x = g.life ?? homeLife(),
    i = x.port,
    c = q.active ?? offer(g),
    last = q.history.find((h) => h.from === i || h.to === i),
    b = bonus(g, c);
  const label = parcels[l][c.kind],
    dest = locals[c.to];
  const run = (e: Parameters<typeof task>[1]) => change(task(g, e));
  return (
    <div className="orders">
      <div className="reputation">
        <span>
          <Coins /> {q.coins}
        </span>
        <span>
          {t("Kepercayaan", "Trust")} {q.trust[i]} / 5
        </span>
      </div>
      {last && (
        <blockquote>
          {last.result === 3
            ? t(
                "Kau menjual titipan itu. Aku masih ingat.",
                "You sold that parcel. I remember.",
              )
            : last.result === 1
              ? t(
                  "Kau menepati janji. Aku percaya padamu.",
                  "You kept your word. I trust you.",
                )
              : t(
                  "Kiriman itu terlambat, tapi setidaknya sampai.",
                  "Late, but the parcel made it.",
                )}
          <br />
          {locals[last.from]} → {locals[last.to]} · {parcels[l][last.kind]} · +
          {last.paid} {t("emas", "gold")}
          {last.roll > 0 && (
            <div className="roll" key={last.when}>
              <Die value={last.roll} />
              {last.roll} + {last.bonus} = {last.roll + last.bonus} · DC 12
            </div>
          )}
        </blockquote>
      )}
      <h3>
        <ScrollText />{" "}
        {q.active
          ? t("Titipan aktif", "Active delivery")
          : t("Papan tugas", "Job board")}
      </h3>
      {!q.active && q.trust[i] < -1 ? (
        <p>
          {t(
            "Aku tak akan menitipkan apa pun sampai kau mengganti rugi.",
            "Make amends before I trust you again.",
          )}
        </p>
      ) : (
        <>
          <p>
            {locals[c.from]} → {dest} · {label}
          </p>
          <small>
            {t("Tepat waktu", "On time")} +{reward(q, c)} ·{" "}
            {t("Terlambat", "Late")} +3 · {t("Bonus busana", "Outfit bonus")} +3
            ✦{" "}
            {
              (l
                ? ["Leather", "Plate", "Emerald cloak", "Star robe"]
                : [
                    "Zirah kulit",
                    "Zirah perak",
                    "Jubah zamrud",
                    "Jubah bintang",
                  ])[c.kind]
            }
          </small>
          {!q.active ? (
            <button onClick={() => run("take")}>
              {t("Terima tugas", "Accept job")}
            </button>
          ) : i !== c.to ? (
            <button onClick={() => change(journey(g, "port" + c.to))}>
              {t("Temui", "Meet")} {dest} · +1 {t("musim", "season")}
            </button>
          ) : (
            <>
              <button className="primary" onClick={() => run("deliver")}>
                {t("Serahkan", "Deliver")} · d20 + {b} · {(9 + b) * 5}%
              </button>
              <button onClick={() => run("sell")}>
                {t("Jual diam-diam", "Sell secretly")} · +14 ·{" "}
                {t("Kepercayaan", "Trust")} −2 / −1
              </button>
            </>
          )}
        </>
      )}
      {q.trust[i] < 0 && (
        <button disabled={q.coins < 3} onClick={() => run("repair")}>
          {t("Ganti rugi", "Make amends")} · −3
        </button>
      )}
      <button
        disabled={q.coins < 5 || g.potions === 2}
        onClick={() => run("buy")}
      >
        {t("Beli ramuan", "Buy potion")} · −5 ({g.potions}/2)
      </button>
    </div>
  );
}
