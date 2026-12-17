import { installCouncil } from "./council.mjs";
// Only run explicitly. Never retry creation after an uncertain response.
const { DND_API_TOKEN: token, ASH_PORT: port = "8080" } = process.env;
if (!token || token.length < 32 || !/^\d{1,5}$/.test(port))
  throw Error("Set DND_API_TOKEN and optional ASH_PORT");
async function create(path, body) {
  const r = await fetch(
    "http://127.0.0.1:" + port + "/api/v1/campaigns" + path,
    {
      method: body ? "POST" : "GET",
      redirect: "error",
      headers: {
        Authorization: "Bearer " + token,
        "Content-Type": "application/json",
      },
      body: JSON.stringify(body),
      signal: AbortSignal.timeout(15000),
    },
  );
  if (!r.ok)
    throw Error(
      "Campaign setup stopped at " +
        (path || "campaign") +
        " (HTTP " +
        r.status +
        "). Check existing records before retrying.",
    );
  return r.json();
}
async function installCast(id) {
  const { added } = await create("/" + id + "/npcs/presets", {});
  console.log("Residents added: " + added);
}
if (process.argv.includes("--cast")) {
  const id = process.env.ASH_CAMPAIGN;
  if (!/^[a-f0-9]{24}$/.test(id || "")) throw Error("Set ASH_CAMPAIGN");
  await installCast(id);
} else if (process.argv.includes("--council")) {
  const id = process.env.ASH_CAMPAIGN;
  if (!/^[a-f0-9]{24}$/.test(id || "")) throw Error("Set ASH_CAMPAIGN");
  const roster = await create("/" + id + "/npcs");
  if (!Array.isArray(roster)) throw Error("No roster");
  await installCouncil(id, create, roster);
  process.exitCode = 0;
} else {
  const { id } = await create("", {
    title: "Menara Pasang",
    created_by: "ashwoven-local",
    description: "Tiga dentang lonceng terdengar dari menara di atas karang.",
    ai_personality: {
      narrative_voice:
        "Bahasa Indonesia. Narasi fantasi pesisir. Jaga konsekuensi pilihan pemain.",
    },
  });
  if (!/^[a-f0-9]{24}$/.test(id)) throw Error("Missing campaign ID");
  console.log("ASH_CAMPAIGN=" + id);
  await create("/" + id + "/characters", {
    name: "Nara",
    type: "player",
    basic_info: {
      race: "human",
      subrace: "standard",
      background: "criminal",
      classes: [{ class: "rogue", subclass: "thief", level: 3 }],
    },
    equipment: {
      weapons: [
        {
          item_id: "starter-rapier",
          name: "Rapier",
          key: "rapier",
          kind: "weapon",
          quantity: 1,
          equipped: true,
          weapon: {
            category: "martial",
            damage_dice: "1d8",
            damage_type: "piercing",
            properties: ["finesse"],
          },
        },
      ],
    },
    ability_scores: {
      strength: 10,
      dexterity: 17,
      constitution: 14,
      intelligence: 12,
      wisdom: 13,
      charisma: 11,
    },
    skills: { stealth: "expertise", investigation: "proficient" },
  });
  await create("/" + id + "/locations", {
    location_id: "ashwoven-shore",
    name: "Pantai Menara Pasang",
    description: "Tiga dentang terdengar. Lyra berdiri di tangga batu.",
    lighting: "dim",
    interactables: [
      {
        name: "Tangga batu",
        state: "intact",
        interactions: ["search", "examine"],
      },
      {
        name: "Segel arsip",
        hidden: true,
        discover_dc: 12,
        state: "intact",
        interactions: ["examine"],
        description: "Akses ke arsip penjaga menara.",
      },
    ],
    exits: [{ direction: "utara", to_location_id: "ashwoven-tower" }],
  });
  await create("/" + id + "/locations", {
    location_id: "ashwoven-tower",
    name: "Menara Pasang",
    description: "Peta tua terbentang di bawah lentera.",
    exits: [{ direction: "selatan", to_location_id: "ashwoven-shore" }],
  });
  await installCast(id);
  console.log("Campaign ready");
}
