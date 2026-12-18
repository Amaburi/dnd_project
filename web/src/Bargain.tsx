import { useState } from "react";
import { locals, parcels, type Contract } from "./quests";
import { Face } from "./Cast";
import { portrait } from "./Character";
import type { Game } from "./game";

export function Bargain({
  g,
  l,
  c,
  pay,
  take,
}: {
  g: Game;
  l: number;
  c: Contract;
  pay: number;
  take: () => void;
}) {
  const [step, set] = useState("hello");
  const t = (id: string, en: string) => (l ? en : id);
  const npc = locals[c.from],
    dest = locals[c.to],
    item = parcels[l][c.kind];
  const intro = [
    t(
      "Vey menutup lubang di dinding dengan punggungnya. Dari balik batu, terdengar air mengalir.",
      "Vey leans against a hole in the wall. Water trickles behind the stone.",
    ),
    t(
      "Elara menunggu sampai langkah pengawal hilang di ujung lorong.",
      "Elara waits for the guard’s footsteps to fade.",
    ),
    t(
      "Bram membalik papan kedai ke sisi ‘Tutup’. Dua pelaut di pojok masih mengawasi pintu.",
      "Bram turns the tavern sign to ‘Closed’. Two sailors in the corner still watch the door.",
    ),
    t(
      "Thir bersiul pendek. Di antara akar, sepasang mata kuning terpejam.",
      "Thir whistles. A pair of yellow eyes closes among the roots.",
    ),
  ][c.from];
  const secret = (
    l
      ? [
          "This seal belongs to the missing harbor master. Someone used it to clear a ship this morning.",
          "There’s a bell inside. If it rings on the crossing, stay away from the rail.",
          "The ink fades at sunrise. The last line names the ship that took the children.",
          "One star moves whenever a ship goes missing. Tonight it’s above us.",
        ]
      : [
          "Segel ini milik syahbandar yang hilang. Pagi tadi seseorang memakainya untuk meloloskan satu kapal.",
          "Di dalam peti ada lonceng kecil. Kalau bunyinya terdengar di tengah laut, jauhi pagar kapal.",
          "Tintanya pudar saat fajar. Baris terakhir menyebut kapal yang membawa anak-anak itu.",
          "Satu bintang berpindah setiap ada kapal hilang. Malam ini posisinya tepat di atas kita.",
        ]
  )[c.kind];
  const questions: Record<string, string> = {
    risk: t(
      "Kenapa kau tak membawanya sendiri?",
      "Why can’t you take it yourself?",
    ),
    money: t("Berapa yang kau bayar?", "What will you pay?"),
    no: t("Aku tak mau terlibat.", "I want no part in this."),
    yes: t("Aku akan membawanya.", "I’ll take it."),
  };
  const lines: Record<string, string> = {
    hello: t(
      `${g.name}, bisa jaga rahasia? Aku perlu orang untuk membawa ${item} ini ke ${dest}. Kau punya waktu sebentar?`,
      `${g.name}, can you keep a secret? I need this ${item} taken to ${dest}. Got a moment?`,
    ),
    risk:
      [
        t(
          "Kalau kulepas batu ini, lorongnya tenggelam.",
          "If I let this stone go, the passage floods.",
        ),
        t(
          "Mereka mengenali cap keluargaku di setiap gerbang.",
          "They know my family seal at every gate.",
        ),
        t(
          "Lihat dua orang itu? Sejak kemarin mereka ikut ke mana pun aku pergi.",
          "See those two? They’ve followed me since yesterday.",
        ),
        t(
          "Aku berjanji menjaga jalan ini sampai bulan terbit.",
          "I swore to guard this path until moonrise.",
        ),
      ][c.from] +
      " " +
      secret,
    money: t(
      `Ada ${pay} keping emas kalau kirimannya lancar. Kalau terlambat, cuma tiga. Jual titipanku dan kita berdua harus berurusan dengan ${dest}.`,
      `${pay} gold for a clean delivery. Three if you’re late. Sell it and we’ll both have to answer to ${dest}.`,
    ),
    no: t(
      "Baiklah. Kalau berubah pikiran, kau tahu di mana mencariku.",
      "All right. You know where to find me if you change your mind.",
    ),
  };
  return (
    <section className="negotiation">
      {step === "hello" ? (
        <i>{intro}</i>
      ) : (
        <div className="voice">
          {portrait(0, 0, g)}
          <p>
            <b>{g.name}</b>
            {questions[step]}
          </p>
        </div>
      )}
      <div className="voice">
        <Face
          name={npc}
          visitor={["Gnome", "Elf", "Dwarf", "Firbolg"][c.from]}
          mood={step === "no" ? 5 : step === "risk" ? 3 : 0}
        />
        <p>
          <b>{npc}</b>
          {lines[step]}
        </p>
      </div>
      {step === "no" ? (
        <button onClick={() => set("hello")}>
          {t("Bicarakan lagi", "Reconsider")}
        </button>
      ) : (
        <>
          {["risk", "money"]
            .filter((x) => step !== x)
            .map((x) => (
              <button key={x} onClick={() => set(x)}>
                {questions[x]}
              </button>
            ))}
          <button className="primary" onClick={take}>
            {t("Terima tugas", "Accept job")}
          </button>
          <button onClick={() => set("no")}>{t("Tolak", "Decline")}</button>
        </>
      )}
    </section>
  );
}
