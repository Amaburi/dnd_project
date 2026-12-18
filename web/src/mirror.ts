import type { World } from "./liveApi.ts";
export function snapshot(w: World, id: string) {
  const a = w.actors.find((v) => v.id === id);
  if (!a) throw Error("Missing hero");
  return {
    campaign: w.campaign,
    actor: id,
    elapsed: w.world.elapsed_minutes ?? 0,
    turn: w.world.tick,
    revision: w.revision,
    hp: a.hp ? String(a.hp.current) + "/" + a.hp.maximum : "—",
    items: a.items.slice(0, 80).map((x) => x.slice(0, 120)),
    party: (w.world.life?.party ?? []).slice(0, 20).map((x) => x.slice(0, 120)),
    scene: (w.scene ?? "").slice(0, 180),
  };
}
export function validMirror(v: ReturnType<typeof snapshot>) {
  return (
    (v.elapsed === undefined ||
      (Number.isSafeInteger(v.elapsed) && v.elapsed >= 0)) &&
    Number.isSafeInteger(v.turn) &&
    v.turn >= 0 &&
    Number.isSafeInteger(v.revision) &&
    v.revision >= 0 &&
    typeof v.hp === "string" &&
    v.hp.length <= 32 &&
    typeof v.scene === "string" &&
    v.scene.length <= 180 &&
    [v.items, v.party].every(
      (a, i) =>
        Array.isArray(a) &&
        a.length <= (i ? 20 : 80) &&
        a.every((x) => typeof x === "string" && x.length <= 120),
    )
  );
}
