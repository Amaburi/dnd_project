import { useState } from "react";
import { Chat, Face } from "./Cast";
import { base, campAction, prices, trades } from "./camp";
import { day } from "./clock";
import { locals } from "./quests";
import type { Game } from "./game";
import { tile } from "./Details";
export function Market({
  g,
  l,
  change,
}: {
  g: Game;
  l: number;
  change: (g: Game) => void;
}) {
  const i = g.life?.port ?? g.trip?.port ?? 0,
    who = locals[i],
    gold = g.ledger?.coins ?? 0,
    c = g.camp ?? base(),
    trust = g.ledger?.trust[i] ?? 0;
  const t = (a: string, b: string) => (l ? b : a);
  const [line, say] = useState(""),
    [tab, select] = useState(0);
  const quote = prices(g);
  const greeting = (
    l
      ? [
          "My relics come with stories. Provisions cost extra.",
          "I left court to see what a gold coin buys today.",
          "Warm your hands by the forge. The soup is on me.",
          "I can read the wind in a page. Shall we trade?",
        ]
      : [
          "Relikku punya cerita. Kalau bekal, tetap bayar.",
          "Aku turun dari istana untuk melihat nilai sekeping emas di pasar.",
          "Hangatkan tanganmu dekat tungku. Supnya gratis hari ini.",
          "Aku membaca angin lewat halaman kitab. Mari bertukar.",
        ]
  )[i];
  const offer = g.bargain?.day === day(g) && g.bargain.port === i;
  const goods = l
    ? ["Buy food", "Buy potion", "Pitch tent", "Sell food", "Sell potion"]
    : [
        "Beli bekal",
        "Beli ramuan",
        "Bangun tenda",
        "Jual bekal",
        "Jual ramuan",
      ];
  return (
    <section className="bazaar">
      <div className="voice">
        <Face name={who} mood={line ? 1 : 0} />
        <p role="status">
          <b>
            {who} · {gold} {t("emas", "gold")}
          </b>
          {line || greeting}
        </p>
      </div>
      <small>
        {t("Bekal", "Food")} {c.food}/5 · {t("Ramuan", "Potions")} {g.potions}/2
        · {t("Kepercayaan", "Trust")} {trust}
      </small>
      <div className="routes">
        {[t("Beli", "Buy"), t("Jual", "Sell"), t("Mengobrol", "Talk")].map(
          (v, k) => (
            <button
              key={k}
              aria-pressed={tab === k}
              onClick={() => {
                select(k);
                say("");
              }}
            >
              {v}
            </button>
          ),
        )}
      </div>
      {tab === 2 ? (
        <Chat key={who} name={who} hero={g} trust={trust} l={l} />
      ) : (
        <>
          {tab === 0 && (
            <button
              disabled={g.bargain?.day === day(g)}
              onClick={() => {
                const next = campAction(g, "haggle");
                if (next === g) return;
                change(next);
                say(
                  trust < 0
                    ? t(
                        "Kembalikan kepercayaanku dulu. Harga tetap.",
                        "Earn back my trust first. The price stands.",
                      )
                    : t(
                        "Sepakat. Kupotong satu emas untuk satu pembelian hari ini.",
                        "Deal. One gold off a single purchase today.",
                      ),
                );
              }}
            >
              {offer && g.bargain?.discount
                ? t("Diskon aktif −1 emas", "Discount active −1 gold")
                : g.bargain?.day === day(g)
                  ? t("Tawar lagi besok", "Bargain tomorrow")
                  : t("Boleh kurang?", "Can you lower the price?")}
            </button>
          )}
          {trades.map((event, j) => {
            if ((tab === 0) !== j < 3) return null;
            const next = campAction(g, event);
            const reason =
              gold < quote[j] && j < 3
                ? t("Emas kurang", "Not enough gold")
                : j < 3
                  ? t("Sudah penuh atau dimiliki", "Full or already owned")
                  : t("Tidak tersedia", "None to sell");
            return (
              <button
                key={event}
                className="goods"
                disabled={next === g}
                onClick={() => {
                  change(next);
                  say(
                    [
                      t(
                        "Kubungkus dua kali supaya tak basah.",
                        "Double wrapped against the rain.",
                      ),
                      t(
                        "Hati-hati, jangan sampai botolnya pecah.",
                        "Mind the glass on the road.",
                      ),
                      t(
                        "Pasak terakhir sudah terpasang. Tidurlah nyenyak.",
                        "The last peg is in. Sleep well.",
                      ),
                      t(
                        "Awak kapal yang baru tiba pasti lapar.",
                        "Those sailors must be hungry.",
                      ),
                      t(
                        "Tabib di dermaga butuh ini. Terima kasih.",
                        "The dock healer needs this. Thank you.",
                      ),
                    ][j] +
                      " " +
                      (j < 3 ? "−" : "+") +
                      quote[j] +
                      t(" emas.", " gold."),
                  );
                }}
              >
                {tile([9, 10, 11, 9, 10][j], "items")}
                <span>
                  {goods[j]} · {j < 3 ? "−" : "+"}
                  {quote[j]}
                  <small>
                    {next === g
                      ? reason
                      : t("Sisa emas", "Balance") +
                        " " +
                        (next.ledger?.coins ?? 0)}
                  </small>
                </span>
              </button>
            );
          })}
        </>
      )}
    </section>
  );
}
