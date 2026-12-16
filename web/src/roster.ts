export const region = (id: number) => (id < 4 ? id : Math.floor(id / 4) - 1);
export const ids = (r: number) => [
  r,
  ...[0, 1, 2, 3].map((i) => 4 + r * 4 + i),
];
export const art = (id: number) =>
  "beast set" + Math.floor(id / 4) + " port" + (id % 4);
export const roster = [
  [
    "Belut Lentera",
    "Lantern Eel",
    12,
    "Pusaran tiap tiga ronde.",
    "Riptide every third round.",
  ],
  [
    "Singa Surya",
    "Solar Lion",
    16,
    "Cangkang di ronde genap.",
    "Shell on even rounds.",
  ],
  [
    "Gurita Badai",
    "Storm Octopus",
    18,
    "Serap saat fokusmu ≥3.",
    "Siphon at 3+ focus.",
  ],
  [
    "Rusa Rembulan",
    "Moon Stag",
    20,
    "Mekar di ronde genap saat HP ≤10.",
    "Bloom on even rounds at 10 HP or less.",
  ],
  [
    "Kelomang Karam",
    "Wreck Hermit",
    14,
    "Cangkang di atas 7 HP.",
    "Shell above 7 HP.",
  ],
  [
    "Ubur Bulan",
    "Moon Jelly",
    13,
    "Serap pada ronde ganjil.",
    "Siphon on odd rounds.",
  ],
  [
    "Golem Karang",
    "Coral Golem",
    19,
    "Mekar setelah Percik.",
    "Bloom after Spark.",
  ],
  [
    "Naga Palung",
    "Trench Dragon",
    25,
    "Pusaran saat HP ≤12, Cangkang sebelum itu.",
    "Riptide at 12 HP or less, Shell before that.",
  ],
  [
    "Gargoyle Merah",
    "Crimson Gargoyle",
    14,
    "Pusaran di ronde kedua lalu tiap tiga ronde.",
    "Riptide on round two, then every third round.",
  ],
  [
    "Merak Permata",
    "Jewel Peacock",
    16,
    "Serap setelah mantra, selain itu Cangkang.",
    "Siphon after a spell, otherwise Shell.",
  ],
  [
    "Elang Kaca",
    "Glass Falcon",
    17,
    "Pusaran setelah Nyanyian.",
    "Riptide after Song.",
  ],
  [
    "Zirah Fajar",
    "Dawn Sentinel",
    24,
    "Cangkang dua ronde, lalu Pusaran.",
    "Two rounds of Shell, then Riptide.",
  ],
  [
    "Albatros Petir",
    "Thunder Albatross",
    15,
    "Pusaran saat fokusmu kosong.",
    "Riptide when focus runs dry.",
  ],
  [
    "Lobster Bara",
    "Ember Lobster",
    17,
    "Cangkang setelah Percik.",
    "Shell after Spark.",
  ],
  [
    "Paus Arwah",
    "Ghost Whale",
    21,
    "Mekar saat fokusmu di bawah dua.",
    "Bloom below two focus.",
  ],
  [
    "Bahtera Kabut",
    "Mist Galleon",
    24,
    "Serap dua ronde, lalu Mekar.",
    "Two rounds of Siphon, then Bloom.",
  ],
  [
    "Raksasa Spora",
    "Spore Giant",
    14,
    "Mekar setelah kamu memulihkan diri.",
    "Bloom after you heal.",
  ],
  [
    "Serigala Perak",
    "Silver Wolf",
    16,
    "Pusaran tiap ronde genap.",
    "Riptide on even rounds.",
  ],
  [
    "Tetua Akar",
    "Root Elder",
    20,
    "Cangkang di ronde ganjil, Mekar di ronde genap.",
    "Shell on odd rounds, Bloom on even rounds.",
  ],
  [
    "Ratu Ngengat",
    "Moth Queen",
    26,
    "Serap saat fokus ≥2. Jika kurang, Pusaran.",
    "Siphon at 2+ focus, otherwise Riptide.",
  ],
] as const;
export function tactic(
  id: number,
  r: number,
  f: number,
  h: number,
  p?: string,
) {
  switch (id) {
    case 0:
      return r % 3 === 0 ? 1 : 0;
    case 1:
      return r % 2 ? 0 : 2;
    case 2:
      return f >= 3 ? 3 : 0;
    case 3:
      return h <= 10 && r % 2 === 0 ? 4 : 0;
    case 4:
      return h > 7 ? 2 : 0;
    case 5:
      return r % 2 ? 3 : 0;
    case 6:
      return p === "spark" ? 4 : 0;
    case 7:
      return h <= 12 ? 1 : 2;
    case 8:
      return r % 3 === 2 ? 1 : 0;
    case 9:
      return p && ["song", "wave", "mend"].includes(p) ? 3 : 2;
    case 10:
      return p === "song" ? 1 : 0;
    case 11:
      return r % 3 ? 2 : 1;
    case 12:
      return f === 0 ? 1 : 0;
    case 13:
      return p === "spark" ? 2 : 0;
    case 14:
      return f < 2 ? 4 : 0;
    case 15:
      return r % 3 ? 3 : 4;
    case 16:
      return p === "mend" || p === "potion" ? 4 : 0;
    case 17:
      return r % 2 ? 0 : 1;
    case 18:
      return r % 2 ? 2 : 4;
    default:
      return f >= 2 ? 3 : 1;
  }
}
