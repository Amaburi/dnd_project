import { clock, withLive, calendar, DAY } from "./clock.ts";
import { Prologue } from "./Origins";
import { Goals } from "./Hub";
import { Trial, Grimoire, Result } from "./Trial";
import { context, locals, parcels } from "./quests";
import { Live } from "./Live";
import { news } from "./realm";
import { lifeText, ports } from "./Story";
import { Map as Atlas } from "lucide-react";
import { Weather } from "./Details";
import { odds } from "./game";
import {
  Builder,
  moods,
  Pack,
  Transfer,
  portrait,
  speakerPortrait,
} from "./Character";
import { Backpack, Users, Smile } from "lucide-react";
import { Die } from "./Die";
import { useState, useRef, useEffect } from "react";
import { createRoot } from "react-dom/client";
import {
  BookOpen,
  Save,
  House,
  ArrowRight,
  Feather,
  Eye,
  KeyRound,
  Music,
  Tent,
  DoorOpen,
  Sparkles,
  MessageCircle,
  Moon,
  Compass,
  Heart,
  ChevronRight,
  X,
  Volume2,
  VolumeX,
} from "lucide-react";
import {
  actions,
  scenes,
  options,
  start,
  step,
  read,
  writeSave,
  parse,
  atCamp,
  fighting,
  names,
  classes,
  type Game,
  type Action,
} from "./game";
import "@fontsource/cinzel/latin-500.css";
import "@fontsource/lora/latin-400.css";
import "./style.css";
const icons = {
  look: Eye,
  key: KeyRound,
  hint: Music,
  door: DoorOpen,
  strike: Sparkles,
  song: Music,
  camp: Tent,
  talk: MessageCircle,
  rest: Moon,
};
function App() {
  const [mapLocked, setMapLocked] = useState(false);
  const [rules, Rules] = useState(false);
  const [preview, setPreview] = useState(0);
  const [lang, L] = useState<0 | 1>(0),
    [page, P] = useState("menu"),
    [game, G] = useState(start("Nara", 0)),
    [draft, D] = useState(""),
    [msg, M] = useState(""),
    [panel, B] = useState(""),
    [sound, S] = useState(false),
    [error, E] = useState(false);
  const dialog = useRef<HTMLDialogElement>(null),
    audio = useRef<AudioContext | null>(null);
  const tr = (id: string, en: string) => (lang ? en : id);
  const scene = game.scene,
    speaker = game.life ? -1 : scenes[scene][0],
    playing = page === "game",
    camp = playing && atCamp(scene),
    battle = fighting(scene),
    last = game.history.at(-1)!;
  const actor = (i: number) => (i === 0 ? game.name : names[i]);
  function load(k: string) {
    try {
      return read(k);
    } catch {
      return null;
    }
  }
  const [auto, setAuto] = useState(() => load("auto"));
  const [manual, setManual] = useState(() => load("manual"));
  useEffect(() => {
    function sync(e: StorageEvent) {
      if (e.key && !e.key.startsWith("ashwoven.")) return;
      setAuto(load("auto"));
      setManual(load("manual"));
    }
    window.addEventListener("storage", sync);
    return () => window.removeEventListener("storage", sync);
  }, []);
  function tone(hz: number) {
    try {
      const ctx = (audio.current ??= new AudioContext());
      void ctx.resume();
      for (const ratio of [1, 2.01, 3.94]) {
        const osc = ctx.createOscillator(),
          v = ctx.createGain();
        osc.frequency.value = hz * ratio;
        osc.connect(v).connect(ctx.destination);
        v.gain.value = 0.075 / ratio;
        v.gain.exponentialRampToValueAtTime(0.0001, ctx.currentTime + 1.7);
        osc.start();
        osc.stop(ctx.currentTime + 1.8);
      }
    } catch {
      S(false);
    }
  }
  function persist(g: Game, key = "auto") {
    try {
      writeSave(g, key);
      if (key === "auto") setAuto(g);
      else setManual(g);
      E(false);
      return true;
    } catch {
      E(true);
      return false;
    }
  }
  function enter(g: Game) {
    G(g);
    D("");
    M("");
    P("game");
    B("");
    persist(g);
  }
  function act(a: Action) {
    const g = step(game, a);
    if (g === game) return;
    enter(g);
    if (sound) tone(g.scene === "miss" ? 146 : 392);
  }
  function home() {
    Rules(false);
    P("menu");
    B("");
    D("");
    M("");
  }
  useEffect(() => {
    document.documentElement.lang = lang ? "en" : "id";
  }, [lang]);
  useEffect(() => {
    if (panel) dialog.current?.showModal();
    else dialog.current?.close();
  }, [panel]);
  const saveTitle = tr("Simpan & muat", "Save & load"),
    journal = tr("Kronik", "Journal");
  const incomplete =
    game.mode === "custom" && game.faces?.filter(Boolean).length !== 8;
  const labels: Record<string, string> = {
    sheet: tr("Karakter", "Character"),
    bag: tr("Tas", "Bag"),
    party: tr("Rombongan", "Party"),
    gallery: tr("Ekspresi", "Expressions"),
    map: tr("Peta", "Map"),
    haven: tr("Kemah & pasar", "Camp & market"),
    explore: tr("Jelajah", "Explore"),
    realm: tr("Takhta & sumpah", "Throne & oath"),
    life: tr("Jejak hidup", "Life story"),
  };
  const liveView = (embedded: boolean) => (
    <Live
      embedded={embedded}
      lockMap={setMapLocked}
      explore={() => B("explore")}
      fallback={(input) => {
        Rules(true);
        const action = parse(game, input);
        if (action) act(action);
        else D(input);
        if (input)
          M(
            tr(
              "AI tidak tersedia. Aturan lokal aktif.",
              "AI unavailable. Local rules active.",
            ),
          );
      }}
      restore={(g) => {
        if (persist(g)) enter(g);
        else throw Error("Save failed");
      }}
      hero={playing ? game : undefined}
      bind={
        playing
          ? (live) => {
              const v = withLive(game, live);
              if (persist(v)) {
                G(v);
                return true;
              }
              return false;
            }
          : undefined
      }
      l={lang}
      summary={playing ? context(game) : undefined}
      pin={
        playing
          ? (line) => {
              const v = {
                ...game,
                notes: [line.slice(0, 1600), ...(game.notes ?? [])].slice(0, 8),
              };
              if (persist(v)) G(v);
            }
          : undefined
      }
    />
  );
  const connected =
    game.unified &&
    location.origin === "http://127.0.0.1:4173" &&
    game.hp > 0 &&
    !game.life?.soul;
  return (
    <main
      className={page + (camp ? " camp" : playing && battle ? " fight" : "")}
    >
      <div className="world">
        {playing && game.life && (
          <div className={"vista port" + game.life.port} />
        )}
      </div>
      <div className="sparks" />
      {playing && <Weather camp={camp} on={sound} />}
      <header>
        <button
          aria-label={tr("Ashwoven · Menu utama", "Ashwoven · Main menu")}
          className="logo"
          onClick={home}
        >
          <Compass />
          Ashwoven
        </button>
        <nav>
          {playing && (
            <>
              <button
                aria-label={journal}
                title={journal}
                onClick={() => B("book")}
              >
                <BookOpen />
              </button>
              <button
                aria-label={saveTitle}
                title={saveTitle}
                onClick={() => B("save")}
              >
                <Save />
              </button>
              <button aria-label="Menu" onClick={home}>
                <House />
              </button>
            </>
          )}
          <button
            aria-label={tr("Bunyi lonceng", "Bell sounds")}
            aria-pressed={sound}
            onClick={() => {
              S(!sound);
              if (!sound) tone(294);
            }}
          >
            {sound ? <Volume2 /> : <VolumeX />}
          </button>
          <button className="language" onClick={() => L(lang ? 0 : 1)}>
            {lang ? "EN" : "ID"}
          </button>
        </nav>
      </header>
      {playing && (
        <div
          className="watch"
          data-season={clock(game).season}
          data-phase={clock(game).phase}
        >
          <span>{["☾", "☼", "☀", "◒"][clock(game).phase]}</span>{" "}
          {clock(game, lang).text}
        </div>
      )}
      {page === "menu" && (
        <section className="title">
          <div className="sigil">✧</div>
          <h1>Ashwoven</h1>
          <div className="divider">✦</div>
          <h2>{tr("Menara Pasang", "The Tide Tower")}</h2>
          {auto && (
            <button className="primary" onClick={() => enter(auto)}>
              {tr("Lanjutkan", "Continue")} · {auto.name}
              <ChevronRight />
            </button>
          )}
          <button
            className={auto ? "" : "primary"}
            onClick={() => {
              G({ ...start("Nara", 0), sex: "f", mode: "race" });
              setPreview(0);
              P("create");
            }}
          >
            {tr("Petualangan baru", "New adventure")}
            <ArrowRight />
          </button>
          {(manual || !playing) && (
            <button onClick={() => B("save")}>
              <Save />
              {saveTitle}
            </button>
          )}
          <button onClick={() => B("online")}>
            {tr("Kelola campaign", "Manage campaign")}
          </button>
          <small>Ashwoven · 1.3.2</small>
        </section>
      )}
      {page === "create" && (
        <section className="createBox">
          <div
            className="hero"
            key={[game.sex, game.race, game.mode, game.role].join()}
          >
            {portrait(0, preview, game)}
            <strong className="crest">
              {game.race} ✦ {classes[game.role]}
            </strong>
          </div>
          <form
            className="glass"
            onSubmit={(e) => {
              e.preventDefault();
              if (incomplete) return;
              P("intro");
              G({
                ...game,
                unified: true,
                faces: game.mode === "custom" ? game.faces : undefined,
                name: game.name.trim() || "Nara",
              });
            }}
          >
            <small>{tr("Tokoh utama", "Protagonist")} · 01</small>
            <h2>{tr("Sang pengelana", "The wanderer")}</h2>
            <label>
              {tr("Nama", "Name")}
              <input
                required
                maxLength={18}
                value={game.name}
                onChange={(e) => G({ ...game, name: e.target.value })}
              />
            </label>
            <Builder g={game} change={G} lang={lang} />
            {game.mode === "race" && (
              <label>
                {tr("Pratinjau ekspresi", "Preview expression")}
                <select
                  value={preview}
                  onChange={(e) => setPreview(Number(e.target.value))}
                >
                  {moods[lang].map((v, i) => (
                    <option key={v} value={i}>
                      {v}
                    </option>
                  ))}
                </select>
              </label>
            )}
            {auto && (
              <p>
                {tr(
                  "Mulai ulang akan mengganti autosave.",
                  "Starting over replaces the autosave.",
                )}
              </p>
            )}
            <button disabled={incomplete} className="primary">
              {tr("Mulai perjalanan", "Set out")}
              <ArrowRight />
            </button>
            <button type="button" onClick={home}>
              {tr("Kembali", "Back")}
            </button>
          </form>
        </section>
      )}
      {page === "intro" && (
        <Prologue g={game} l={lang} begin={() => enter(game)} />
      )}
      {playing && game.tides?.arena ? (
        <Trial g={game} l={lang} change={enter} />
      ) : (
        playing && (
          <>
            <aside>
              <div className="tools">
                {[Heart, Backpack, Users, Smile, Atlas].map((Icon, i) => {
                  const id = Object.keys(labels)[i];
                  return (
                    <button
                      key={id}
                      disabled={id === "map" && mapLocked}
                      title={labels[id]}
                      aria-label={labels[id]}
                      onClick={() => B(id)}
                    >
                      <Icon />
                      {i === 0 ? (
                        connected && !rules ? (
                          (game.live?.state?.hp ?? "HP")
                        ) : (
                          game.hp + "/12"
                        )
                      ) : (
                        <em>{labels[id]}</em>
                      )}
                    </button>
                  );
                })}
              </div>

              <span>
                {game.life || game.trip
                  ? ports(lang)[game.life?.port ?? game.trip?.port ?? 0]
                  : camp
                    ? tr("Kemah", "Camp")
                    : tr("Menara Pasang", "Tide Tower")}
              </span>
            </aside>
            {connected && !rules ? (
              <div className="canvas glass">{liveView(true)}</div>
            ) : (
              <section className={"stage" + (speaker < 0 ? " idle" : "")}>
                {speaker >= 0 && (
                  <div key={scene} className="hero">
                    {speakerPortrait(speaker, scene, game)}
                  </div>
                )}
                <div className="story">
                  {battle && (
                    <div className="foe">
                      {tr("Penjaga Pasang", "Tidekeeper")}{" "}
                      <meter min="0" max="8" value={game.foe} /> {game.foe}/8
                    </div>
                  )}
                  <div className="name">
                    <span>✧</span>
                    {speaker < 0
                      ? tr("Sekitar", "Surroundings")
                      : actor(speaker)}
                    <em>
                      {speaker === 3
                        ? "Dungeon Master"
                        : speaker === 0
                          ? classes[game.role]
                          : classes[speaker]}
                    </em>
                  </div>
                  <p aria-live="polite">
                    {game.life
                      ? lifeText(game.life, lang) + " " + news(game, lang)
                      : scenes[scene][lang + 1]}
                  </p>
                  {last.roll && (
                    <div className="roll" key={game.history.length + scene}>
                      <Die value={last.roll} /> d20 ({last.roll}) + {last.bonus}{" "}
                      = {last.roll + last.bonus!} · DC {last.dc}{" "}
                      <strong>
                        {last.roll + last.bonus! >= last.dc!
                          ? tr("Berhasil", "Success")
                          : tr("Gagal", "Failure")}
                      </strong>
                    </div>
                  )}
                  {battle && (
                    <div className="turn">
                      {tr("Giliranmu", "Your turn")} · {tr("Urai", "Unweave")}{" "}
                      −4 HP · {tr("Lagu menenangkan", "Song pacifies")} ·{" "}
                      {tr("Balasan", "Counter")} −{game.outfit === 1 ? 2 : 3} HP
                    </div>
                  )}
                  {scene === "end" && !game.life?.soul && (
                    <Result g={game} l={lang} />
                  )}
                  {game.hp > 0 && (
                    <button className="jobLink" onClick={() => B("tome")}>
                      ✦ {tr("Kitab Pasang", "Tide Grimoire")}
                    </button>
                  )}
                  {scene === "end" && game.hp > 0 && (
                    <button className="jobLink" onClick={() => B("haven")}>
                      {labels.haven}
                    </button>
                  )}
                  <div className="choices">
                    {(scene === "end" ||
                      (game.unified && !battle && game.hp > 0)) &&
                      !game.life?.soul && (
                        <button onClick={() => B("explore")}>
                          {labels.explore}
                        </button>
                      )}
                    {scene === "end" && (
                      <>
                        {!game.life?.soul && (
                          <button onClick={() => B("realm")}>
                            {labels.realm}
                          </button>
                        )}
                        <button className="primary" onClick={() => B("life")}>
                          {tr("Jejak hidup", "Life story")}
                        </button>
                        <button onClick={() => B("map")}>
                          {tr("Berlayar", "Set sail")}
                        </button>
                      </>
                    )}
                    {options(game).map((a) => {
                      const Icon = icons[a];
                      return (
                        <button
                          key={a}
                          aria-label={actions[a][lang]}
                          onClick={() => act(a)}
                        >
                          <Icon />
                          {actions[a][lang]}
                          {battle && (
                            <span className="chance">
                              {odds(game, a).chance}%
                            </span>
                          )}
                        </button>
                      );
                    })}
                  </div>
                  {scene !== "end" ? (
                    <form
                      className="composer"
                      onSubmit={(e) => {
                        e.preventDefault();
                        const a = parse(game, draft);
                        if (a) act(a);
                        else
                          M(
                            tr(
                              "Pilih satu aksi di atas atau ketik kata kuncinya.",
                              "Choose a single action above or type its keyword.",
                            ),
                          );
                      }}
                    >
                      <input
                        aria-label={tr("Tindakan", "Action")}
                        maxLength={180}
                        placeholder={tr(
                          "Tulis tindakanmu…",
                          "Write your action…",
                        )}
                        value={draft}
                        onChange={(e) => {
                          D(e.target.value);
                          M("");
                        }}
                      />
                      <button aria-label={tr("Kirim", "Send")}>
                        <Feather />
                      </button>
                    </form>
                  ) : (
                    <button className="primary" onClick={home}>
                      {tr("Tamat · Kembali ke menu", "The end · Main menu")}
                    </button>
                  )}
                  {game.ledger?.active && (
                    <button className="jobLink" onClick={() => B("explore")}>
                      {parcels[lang][game.ledger.active.kind]} →{" "}
                      {locals[game.ledger.active.to]}
                    </button>
                  )}
                  {game.live?.state && (
                    <details className="betaArchive">
                      <summary>
                        {tr("Catatan sesi AI", "AI session record")} ·{" "}
                        {game.live.state.turn} · HP {game.live.state.hp}
                      </summary>
                      <p>{game.live.state.scene}</p>
                      <p>Party · {game.live.state.party.join(", ") || "—"}</p>
                      <p>
                        {tr("Tas", "Bag")} ·{" "}
                        {game.live.state.items.join(", ") || "—"}
                      </p>
                    </details>
                  )}
                  {(!game.unified || connected) &&
                    (game.hp > 0 || game.live) && (
                      <button
                        className="jobLink"
                        onClick={() => (connected ? Rules(false) : B("online"))}
                      >
                        ✧{" "}
                        {connected
                          ? tr("Kembali ke dunia", "Return to world")
                          : tr("Kelola campaign", "Manage campaign")}
                      </button>
                    )}
                  <small role="status">
                    {msg ||
                      tr(
                        "Aturan lokal · pilih aksi atau ketik kata kunci",
                        "Local rules · choose an action or enter keywords",
                      )}
                  </small>
                </div>
              </section>
            )}
          </>
        )
      )}
      {error && (
        <div role="alert">
          {tr("Gagal menyimpan di browser.", "Browser save unavailable.")}
        </div>
      )}
      <dialog ref={dialog} className={"glass " + panel} onCancel={() => B("")}>
        <button
          className="close"
          aria-label={tr("Tutup", "Close")}
          onClick={() => B("")}
        >
          <X />
        </button>
        <h2>
          {panel === "tome"
            ? tr("Kitab Pasang", "Tide Grimoire")
            : panel === "online"
              ? "Sera · AI"
              : panel === "book"
                ? journal
                : (labels[panel] ?? saveTitle)}
        </h2>
        {panel === "tome" ? (
          <Grimoire
            g={game}
            l={lang}
            change={(v) => {
              if (v.tides?.arena) enter(v);
              else {
                G(v);
                persist(v);
              }
            }}
          />
        ) : panel === "online" ? (
          liveView(false)
        ) : labels[panel] ? (
          <Pack
            key={panel}
            tab={panel}
            g={game}
            lang={lang}
            change={(v) => {
              if (sound)
                tone(
                  v.life?.port !== game.life?.port
                    ? 440
                    : v.ledger?.coins !== game.ledger?.coins
                      ? 660
                      : 330,
                );
              if (persist(v)) G(v);
            }}
          />
        ) : panel === "book" ? (
          <>
            <Goals g={game} l={lang} open={B} />
            {game.notes?.map((n, i) => (
              <article key={"n" + i}>
                <small>Sera · AI</small>
                <p>{n}</p>
              </article>
            ))}
            {game.ledger && (
              <>
                <h3>
                  {tr("Kepercayaan", "Trust")} · {game.ledger.coins}{" "}
                  {tr("emas", "gold")}
                </h3>
                <p>
                  {locals
                    .map((n, i) => n + " " + game.ledger!.trust[i])
                    .join(" · ")}
                </p>
                {game.ledger.history.map((h, i) => (
                  <article key={"q" + i}>
                    <small>
                      {calendar((h.when - 1) * DAY, lang).date} ·{" "}
                      {locals[h.from]} → {locals[h.to]}
                    </small>
                    <p>
                      {parcels[lang][h.kind]} ·{" "}
                      {
                        (lang
                          ? ["", "Delivered", "Delayed", "Sold"]
                          : ["", "Terkirim", "Terlambat", "Dijual"])[h.result]
                      }{" "}
                      · +{h.paid}
                    </p>
                  </article>
                ))}
              </>
            )}
            {[...game.history].reverse().map((h, i) => (
              <article key={i}>
                <small>
                  {h.action ? actions[h.action][lang] : "✧"}{" "}
                  {h.roll && " · d20 " + h.roll}
                </small>
                <p>{scenes[h.scene][lang + 1]}</p>
              </article>
            ))}
          </>
        ) : (
          <>
            {playing && (
              <button
                className="primary"
                onClick={() => {
                  if (persist(game, "manual")) B("");
                }}
              >
                {manual
                  ? tr("Timpa slot manual", "Overwrite manual slot")
                  : tr("Simpan manual", "Save manually")}
              </button>
            )}
            <Transfer
              g={playing ? game : (auto ?? undefined)}
              lang={lang}
              enter={enter}
            />
            {[auto, manual].map(
              (s, i) =>
                s && (
                  <article key={i}>
                    <small>
                      {i ? "Manual" : "Autosave"} · {s.name} · {s.hp} HP
                    </small>
                    <p>
                      {s.life
                        ? lifeText(s.life, lang) + " " + news(s, lang)
                        : scenes[s.scene][lang + 1]}
                    </p>
                    <button onClick={() => enter(s)}>
                      {tr("Muat", "Load")}{" "}
                      {i
                        ? tr("dan ganti autosave", "and replace autosave")
                        : ""}
                    </button>
                  </article>
                ),
            )}
            {error && tr("Penyimpanan tidak tersedia", "Storage unavailable")}
          </>
        )}
      </dialog>
    </main>
  );
}
createRoot(document.getElementById("root")!).render(<App />);
