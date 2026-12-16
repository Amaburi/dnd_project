const seats = [
  {
    name: "Lyra",
    role: "Penjaga peta",
    mandate: "relief",
    personality: "Teliti dan berhati-hati.",
    motivations: "Jaga persediaan pangan warga.",
  },
  {
    name: "Ranu",
    role: "Kapten penjaga",
    mandate: "patrol",
    personality: "Tegas dan cepat curiga.",
    motivations: "Jaga keamanan dermaga, lindungi saksi.",
  },
  {
    name: "Mira",
    role: "Utusan serikat",
    mandate: "trade",
    personality: "Pragmatis, menghitung risiko.",
    motivations: "Pulihkan kas kota dan buka perdagangan.",
  },
];
export async function installCouncil(id, create, existing) {
  const missing = seats.filter(
    (s) =>
      !existing.some(
        (n) =>
          n.mandate === s.mandate ||
          (s.name === "Lyra" &&
            n.name === s.name &&
            n.role === s.role &&
            !n.mandate),
      ),
  );
  for (const s of missing)
    if (existing.some((n) => n.name.toLowerCase() === s.name.toLowerCase()))
      throw Error("Seat name already in use: " + s.name);
  for (const s of missing) await create("/" + id + "/npcs", s);
  console.log("Council seats added: " + missing.length);
}
