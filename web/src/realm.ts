import { clock } from "./clock.ts";
import type { Game } from "./game.ts";
export function faceFor(index: number, sex?: "f" | "m") {
  if (index === 3 && sex === "f") return "nara";
  return !sex || [1, 3, 5, 6, 8, 10].includes(index) === (sex === "f")
    ? "ancestry"
    : "kin";
}
export const emptyRealm = () => ({ cargo: 0, pact: 0, rule: 0 });
export type Realm = ReturnType<typeof emptyRealm>;
export function standing(w: Realm) {
  return [
    (w.cargo === 1 ? 2 : w.cargo === 2 ? -1 : 0) + (w.pact === 1 ? 2 : 0),
    (w.cargo === 2 ? 2 : w.cargo === 1 ? -1 : 0) + (w.pact === 2 ? 2 : 0),
  ];
}
export function validRealm(w: Realm) {
  if (!w || ![w.cargo, w.pact, w.rule].every((n) => [0, 1, 2].includes(n)))
    return false;
  return !w.rule || (!!w.cargo && !!w.pact && standing(w)[w.rule - 1] >= 1);
}
export function decree(g: Game, field: keyof Realm, v: number): Game {
  const w = g.realm ?? emptyRealm();
  if (
    g.scene !== "end" ||
    g.life?.soul ||
    w[field] ||
    g.life?.port !== { cargo: 2, pact: 3, rule: 1 }[field] ||
    ![1, 2].includes(v)
  )
    return g;
  const realm = { ...w, [field]: v };
  return validRealm(realm) ? { ...g, realm } : g;
}
export function news(g: Game, l: number) {
  const w = g.realm,
    x = g.life;
  if (!w || !x || x.soul) return "";
  const lines = l
    ? [
        "A blockade begins. The fleet refuses the new tribute.",
        "Royal grain ships arrive under escort.",
        "The captains open a free market on the quay.",
        "Court officials leave the harbour in protest.",
        "The palace hoists its seal. The docks are rationing flour.",
        "Bakers relight their ovens on the quay. The palace calls a council.",
      ]
    : [
        "Armada menolak upeti baru. Blokade dimulai.",
        "Kapal gandum kerajaan tiba dengan pengawalan.",
        "Para kapten membuka pasar bebas di dermaga.",
        "Utusan istana meninggalkan pelabuhan sebagai tanda protes.",
        "Istana mengibarkan panji. Tepung di dermaga mulai dijatah.",
        "Tungku roti di dermaga menyala lagi. Istana memanggil dewan.",
      ];
  return w.rule
    ? lines[(w.rule - 1) * 2 + (clock(g).serial % 2)]
    : w.cargo
      ? lines[3 + w.cargo]
      : "";
}
