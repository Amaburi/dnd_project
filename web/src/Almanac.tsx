import type { Game } from "./game";
import { clock, DAY, duration, wait, calendar, now } from "./clock";
export function Almanac({
  g,
  l,
  change,
}: {
  g: Game;
  l: number;
  change: (v: Game) => void;
}) {
  const c = clock(g, l);
  return (
    <details className="almanac">
      <summary>{c.text}</summary>
      <p>
        {
          (l
            ? [
                "Mild seas. Normal sailing times.",
                "Tailwinds shorten the crossing.",
                "Fog slows ships by 25%.",
                "Winter storms add 50% to crossings.",
              ]
            : [
                "Laut tenang. Kapal berlayar seperti biasa.",
                "Angin buritan mempercepat perjalanan.",
                "Kabut memperlambat pelayaran 25%.",
                "Badai menambah waktu pelayaran 50%.",
              ])[c.season]
        }
      </p>
      {[60, 480, DAY, 7 * DAY, 30 * DAY].map((m) => (
        <button
          key={m}
          aria-label={(l ? "Wait " : "Tunggu ") + duration(m, l)}
          disabled={wait(g, m) === g}
          onClick={() => {
            if (
              m >= 7 * DAY &&
              !confirm(
                (l ? "Wait until " : "Tunggu sampai ") +
                  calendar(now(g) + m, l).text +
                  "?",
              )
            )
              return;
            change(wait(g, m));
          }}
        >
          {l ? "Wait" : "Tunggu"} {duration(m, l)}
        </button>
      ))}
    </details>
  );
}
