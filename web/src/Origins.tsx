import { type Game, classes, races } from "./game";
import { catalog } from "./catalog";
import { portrait } from "./Character";
import { useState } from "react";

const roles = [
  "Ahli menyelinap dan menyerang dari celah|Rentan saat terkepung|Stealth and precision strikes|Vulnerable when surrounded",
  "Petarung garis depan yang andal|Sulit menjangkau musuh terbang tanpa senjata jarak jauh|Reliable frontline defender|Needs ranged gear against flying foes",
  "Pandai berunding dan menyemangati sekutu|Kurang tahan serangan langsung|Persuasion and support|Fragile on the front line",
  "Tahan pukulan dalam amarah|Sulit menghadapi lawan yang menjaga jarak|Absorbs blows while raging|Struggles against mobile ranged foes",
  "Penyembuhan dan perlindungan suci|Sihir kuat menghabiskan slot|Healing and divine protection|Strong spells cost slots",
  "Beradaptasi lewat sihir alam dan wujud hewan|Pilihan wujud terbatas di awal|Nature magic and animal forms|Few forms early on",
  "Gerak cepat dan serangan beruntun|Teknik khusus menguras ki|Fast movement and rapid strikes|Special techniques drain ki",
  "Zirah berat dan hantaman suci|Hantaman kuat menguras slot sihir|Heavy armor and divine strikes|Smites consume spell slots",
  "Pelacak dan pemanah ulung|Butuh ruang untuk membidik|Tracking and archery|Needs room to shoot",
  "Bisa mengubah cara kerja mantra|Sedikit mantra yang dikenal|Can reshape spells|Few spells known",
  "Sihir perjanjian pulih saat istirahat pendek|Slot sihir terbatas|Pact magic recovers on short rests|Very few spell slots",
  "Pilihan mantra luas|Daya tahan fisik rendah|Wide spell selection|Low physical durability",
];
const origins = [
  "Tangguh menghadapi racun|Langkah pendek|Resists poison|Short stride",
  "Peka dalam gelap|Tak kebal terhadap racun|Keen sight in darkness|No innate poison immunity",
  "Gesit di sela musuh|Sulit memakai senjata berat|Slips between foes|Heavy weapons are awkward",
  "Fleksibel dalam berbagai peran|Butuh cahaya di tempat gelap|Adaptable across roles|Needs light in darkness",
  "Napas elemental sesuai garis darah|Terbatas sebelum istirahat|Elemental breath by ancestry|Limited uses between rests",
  "Tangguh terhadap sihir yang mengusik pikiran|Langkah pendek|Resists mental magic|Short stride",
  "Luwes bergaul dan melihat dalam gelap|Tak mewarisi semua bakat elf|Versatile social skills and darkvision|Lacks full elven training",
  "Mampu bertahan dari pukulan fatal|Daya tahan itu perlu dipulihkan|Can endure a fatal blow|Needs rest to do so again",
  "Tahan api|Perlindungan itu tak mencakup es|Fire resistance|No matching protection from frost",
  "Cahaya pemulih|Pemakaian terbatas per hari|Healing light|Limited daily use",
  "Beradaptasi dengan unsur asal|Keunggulan bergantung pada varian|Elemental affinity|Benefits depend on variant",
  "Kuat membawa beban dan menahan benturan|Tubuh besar sulit disembunyikan|Powerful build and endurance|Hard to conceal",
  "Memanjat dan berlari cepat|Perlu berhenti untuk memulihkan sprint|Climbing and bursts of speed|Must pause to recover speed",
  "Berkomunikasi dengan alam|Sihir penyamaran singkat|Communicates with nature|Brief magical disguise",
];
export function Guide({ g, l }: { g: Game; l: number }) {
  return (
    <div className="traits">
      {[roles[g.role], origins[races.indexOf(g.race)]].map((row, i) => {
        const [plus, minus] = row.split("|").slice(2 * l);
        return (
          <article key={i}>
            <b>{i ? g.race : classes[g.role]}</b>
            <div>＋ {plus}</div>
            <div>− {minus}</div>
          </article>
        );
      })}
      <small>
        {l
          ? "Roleplaying guide · Some traits are story cues only."
          : "Panduan bermain peran · Sebagian ciri hanya berlaku dalam cerita."}
      </small>
    </div>
  );
}
const past = [
  "merawat nama mereka yang hilang di laut|kept a shrine to the drowned",
  "menjual peta palsu pelabuhan|sold forged harbor maps",
  "menyelundupkan barang lewat terowongan pasang|smuggled goods through tidal tunnels",
  "menyanyikan balada pelaut di kedai Bram|sang sailors’ ballads at Bram’s tavern",
  "menyelamatkan awak kapal karam|rescued a shipwrecked crew",
  "memperbaiki roda gigi mercusuar|repaired the lighthouse gears",
  "hidup sendirian di gua pantai|lived in a sea cave",
  "mewakili keluarga di dewan pelabuhan|represented your house on the harbor council",
  "menuntun kafilah melewati rawa asin|guided caravans across the salt marshes",
  "meneliti catatan kapal yang hilang|studied records of missing vessels",
  "mengarungi selat ini bersama awak kapal terakhir|sailed these straits with the last crew",
  "menjaga gerbang pelabuhan saat pengepungan|guarded the harbor during the siege",
  "tidur di bawah dermaga dan hafal setiap jalan tikus|slept beneath the docks and knew every alley",
];
export function Prologue({
  g,
  l,
  begin,
}: {
  g: Game;
  l: number;
  begin: () => void;
}) {
  const [step, next] = useState(0),
    t = (a: string, b: string) => (l ? b : a);
  const work = past[catalog.backgrounds.indexOf(g.background)].split("|")[l];
  return (
    <section className="opening glass">
      <small>Menara Pasang · 0{step + 1} / 03</small>
      <h2>
        {
          [
            t("Laut yang lupa", "The forgetful sea"),
            g.name,
            t("Ketukan keempat", "The fourth knock"),
          ][step]
        }
      </h2>
      {step === 1 && portrait(0, 0, g)}
      <p>
        {
          [
            t(
              "Dulu, setiap kapal yang pulang menyalakan satu jendela di Menara Pasang. Tujuh malam lalu, semua jendela padam. Pagi harinya, satu nama lenyap dari setiap buku keluarga di pelabuhan.",
              "Every returning ship once lit a window in Tide Tower. Seven nights ago, every window went dark. By dawn one name had vanished from each family register in the harbor.",
            ),
            t(
              `Kau seorang ${g.race} dengan keahlian ${classes[g.role]}. Dulu kau ${work}. Kini hanya kau yang ingat suara seorang anak yang biasa menghitung kapal di dermaga.`,
              `You are a ${g.race} ${classes[g.role]}. You once ${work}. Only you remember the child who counted ships on the pier.`,
            ),
            t(
              "Kau tiba sendirian, menggenggam kunci yang ditinggalkan anak itu. Di kejauhan, Lyra sang pemusik mengikat perahunya. Kael, penjaga pantai, menyalakan api di kaki tebing. Tiga dentang. Lalu satu ketukan dari dalam menara.",
              "You arrive alone with the child’s key. Lyra, a musician, ties up her boat. Kael, a coast guard, lights a fire beneath the cliff. Three bells. Then a knock from inside the tower.",
            ),
          ][step]
        }
      </p>
      {step < 2 ? (
        <>
          <button className="primary" onClick={() => next(step + 1)}>
            {step
              ? t("Ikuti jejak anak itu", "Follow the child’s trail")
              : t("Siapa aku?", "Who am I?")}
          </button>
          <button onClick={begin}>{t("Lewati prolog", "Skip prologue")}</button>
        </>
      ) : (
        <button className="primary" onClick={begin}>
          {t("Dekati menara", "Approach the tower")}
        </button>
      )}
    </section>
  );
}
