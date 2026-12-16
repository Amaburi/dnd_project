import type { World } from "./liveApi";
const labels: Record<string, [string, string]> = {
  vouch: ["Membela reputasi kelompok", "Vouched for the party"],
  denounce: ["Mengecam kelompok", "Denounced the party"],
  petition: ["Petisi diajukan", "Petition submitted"],
  relay: ["Menyampaikan kabar kepada", "Passed news to"],
  initiative: ["Bertindak mandiri", "Took initiative"],
  enacted: ["Kebijakan disahkan", "Policy adopted"],
  deadlock: ["Sidang buntu", "Council deadlock"],
  relief: ["Bantuan pangan", "Food relief"],
  patrol: ["Patroli", "Patrol"],
  trade: ["Perdagangan", "Trade"],
  mandate: ["Mandat", "Mandate"],
  pressure: ["Situasi kota", "City needs"],
  funds: ["Kas menipis", "Low treasury"],
  distrust: ["Kecurigaan", "Distrust"],
  alliance: ["Aliansi", "Alliance"],
  helped: ["Memberi bantuan", "Offered help"],
  kept_promise: ["Menepati janji", "Kept a promise"],
  paid_generously: ["Membayar lebih", "Paid generously"],
  saved_life: ["Menyelamatkan nyawa", "Saved a life"],
  defended_them: ["Membela", "Defended"],
  insulted: ["Menghina", "Insulted"],
  threatened: ["Mengancam", "Threatened"],
  stole_from: ["Mencuri", "Stole from"],
  broke_promise: ["Mengingkari janji", "Broke a promise"],
  attacked: ["Menyerang", "Attacked"],
  killed_someone_they_loved: ["Membunuh orang terdekat", "Killed a loved one"],
  pending: ["Laporan tertunda", "Report pending"],
  averted: ["Laporan dibatalkan", "Report withdrawn"],
  filed: ["Penjaga menerima laporan", "Report filed"],
  endorsement: ["Dukungan untukmu", "Endorsement"],
  archive: ["Akses arsip terbuka", "Archive unlocked"],
};
const signed = (n: number) => (n > 0 ? "+" + n : String(n));
export function WorldLedger({ data, l }: { data: World; l: number }) {
  const { world: w, difficulty: d } = data;
  const t = (id: string, en: string) => (l ? en : id);
  const c = w.council;
  const people = t("Warga", "Community"),
    watch = t("Penjaga", "Watch");
  const label = (k: string) => labels[k]?.[l ? 1 : 0] ?? k;
  return (
    <section
      className="world-ledger"
      aria-label={t("Dampak dunia", "World impact")}
    >
      <div className="ledger-top">
        <b>{t("Jejak dunia", "World ledger")}</b>
        <span>
          {t("Giliran", "Turn")} {w.tick}
        </span>
      </div>
      <div className="standings">
        {[
          [people, w.locals],
          [watch, w.watch],
        ].map(([name, v]) => (
          <div key={name}>
            <span>
              {name} <b>{signed(Number(v))}</b>
            </span>
            <meter aria-label={String(name)} min="-100" max="100" value={v} />
          </div>
        ))}
      </div>
      {c && (
        <details className="port-council">
          <summary>
            {t("Dewan Pelabuhan", "Harbor council")} · {t("Sidang", "Vote")} #
            {c.vote_at}
          </summary>
          <div className="port-stats">
            {[
              [t("Kas", "Funds"), c.treasury],
              [t("Kelaparan", "Hunger"), c.hunger],
              [t("Kerusuhan", "Unrest"), c.unrest],
            ].map(([label, n]) => (
              <span key={label}>
                {label}
                <b>{n}/10</b>
              </span>
            ))}
          </div>
          <p>
            {c.deadlock
              ? t("Sidang terakhir buntu", "Last vote deadlocked")
              : c.enacted
                ? label(c.enacted) + " · " + c.chair
                : t("Menunggu sidang pertama", "First vote pending")}
          </p>
          {c.lobby && (
            <p>
              {t("Petisi aktif", "Active petition")} · {label(c.lobby)}
            </p>
          )}
          {c.votes?.map((v) => (
            <p key={v.seat}>
              <b>{v.name}</b> → {label(v.choice)} · {label(v.reason)}
            </p>
          ))}
          {c.pacts?.map((p) => (
            <small key={p.a + p.b}>
              {label(p.a)} ↔ {label(p.b)} · {signed(p.trust)}
            </small>
          ))}
          <p>
            {t(
              "Coba bujuk dewan lewat Tindakan bebas. Dua suara dibutuhkan untuk mengesahkan kebijakan.",
              "Try lobbying through Free action. Two votes pass a motion.",
            )}
          </p>
          {data.npcs
            .filter((n) => n.seat)
            .map((n) => (
              <div key={n.name}>
                <b>{n.name}</b> · {label(n.seat!)}{" "}
                {n.news && (
                  <small>
                    #{n.news.tick} · {t("Kabar dari", "News from")}{" "}
                    {n.news.source} · {label(n.news.outcome)} (
                    {signed(n.news.impact)})
                  </small>
                )}
              </div>
            ))}
        </details>
      )}
      {w.pending?.map((p) => (
        <p key={p.from} className="report">
          <b>
            {p.name} · {label(p.cause)}
          </b>
          <br />
          {t("Laporan masuk pada giliran", "Report due on turn")} {p.due} (
          {p.due - w.tick} {t("tersisa", "left")}).{" "}
          {t(
            "Bantu dia atau tepati janji sebelum giliran itu berakhir. Jika tidak, reputasi penjaga turun 15.",
            "Help them or keep a promise by the end of that turn. Otherwise Watch standing drops by 15.",
          )}
        </p>
      ))}
      <details>
        <summary>{t("Dampak & riwayat", "Effects & history")}</summary>
        <p>
          {t("Perubahan tingkat kesulitan", "Difficulty adjustments")} ·
          Persuasion {signed(d.persuasion)} · Investigation{" "}
          {signed(d.investigation)} · Stealth {signed(d.stealth)}
        </p>
        <small>
          {t(
            "Angka negatif mempermudah uji. Hanya aksi pemain yang tercatat memajukan giliran.",
            "Negative values make checks easier. Only recorded player actions advance time.",
          )}
        </small>
        {w.archive && <p>✦ {label("archive")}</p>}
        {!w.recent?.length && (
          <p>
            {t(
              "Belum ada perubahan reputasi atau penemuan.",
              "No reputation changes or discoveries yet.",
            )}
          </p>
        )}
        <ol>
          {w.recent
            ?.slice()
            .reverse()
            .map((e, i) => (
              <li key={i}>
                <b>#{e.tick}</b> {e.actor} · {label(e.kind)}{" "}
                {e.name &&
                  "· " +
                    (["petition", "initiative", "enacted"].includes(e.kind)
                      ? label(e.name)
                      : e.name)}{" "}
                {e.origin && e.origin !== e.tick ? "← #" + e.origin : ""}
                {(e.locals !== 0 || e.watch !== 0) && (
                  <small>
                    {[
                      e.locals ? people + " " + signed(e.locals) : "",
                      e.watch ? watch + " " + signed(e.watch) : "",
                    ]
                      .filter(Boolean)
                      .join(" · ")}
                  </small>
                )}
              </li>
            ))}
        </ol>
      </details>
    </section>
  );
}
