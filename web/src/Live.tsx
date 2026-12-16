import { useState, useEffect } from "react";
type Actor = { name: string; character_id: string };
async function get(path: string) {
  const r = await fetch(path, { signal: AbortSignal.timeout(9000) });
  if (!r.ok) throw Error();
  return r.json();
}
export function Live({
  l,
  summary,
  pin,
}: {
  l: number;
  summary?: string;
  pin?: (line: string) => void;
}) {
  const [saved, mark] = useState(false);
  const t = (a: string, b: string) => (l ? b : a);
  const [actors, A] = useState<Actor[]>([]),
    [id, I] = useState(""),
    [title, T] = useState(""),
    [draft, D] = useState(""),
    [scene, S] = useState(""),
    [log, L] = useState(""),
    [answer, R] = useState(""),
    [busy, B] = useState(false),
    [problem, P] = useState(""),
    [key, K] = useState("");
  const local = location.origin === "http://127.0.0.1:4173";
  async function refresh() {
    B(true);
    try {
      const [c, s, h] = await Promise.all([
        get("/characters"),
        get("/sessions/active"),
        get("/events/recent"),
      ]);
      if (!Array.isArray(c) || !c.length || !s.id) throw Error();
      A(c);
      I((old) =>
        c.some((a) => a.character_id === old) ? old : c[0].character_id,
      );
      T(s.title);
      L(h.context || "");
      P("");
    } catch {
      A([]);
      P(
        t(
          "Periksa jembatan lokal, karakter dan sesi aktif.",
          "Check the bridge, characters and active session.",
        ),
      );
    } finally {
      B(false);
    }
  }
  useEffect(() => {
    if (local) void refresh();
  }, []);
  async function send() {
    if (!draft.trim() || busy || !id) return;
    const k = key || crypto.randomUUID();
    K(k);
    B(true);
    P("");
    R("");
    mark(false);
    try {
      const r = await fetch("/actions", {
        method: "POST",
        headers: { "Content-Type": "application/json", "Idempotency-Key": k },
        body: JSON.stringify({ input: draft.trim(), scene, character_id: id }),
        signal: AbortSignal.timeout(70000),
      });
      if (!r.ok) throw Error();
      const data = await r.json();
      const line = data.needs_clarification
        ? data.clarification
        : data.narration;
      R(
        [line, data.warning].filter(Boolean).join(" · ") ||
          t("Periksa riwayat.", "Check history."),
      );
      K("");
      if (!data.needs_clarification) D("");
    } catch {
      P(
        t(
          "Status aksi belum pasti. Cek riwayat sebelum lanjut.",
          "Action status unknown. Check history before continuing.",
        ),
      );
    } finally {
      B(false);
    }
  }
  if (!local)
    return (
      <p>
        {t(
          "Mode ini perlu server lokal. Dari source ZIP jalankan npm run live sesuai README lalu buka",
          "Start npm run live from the source ZIP as described in README and open",
        )}{" "}
        http://127.0.0.1:4173
      </p>
    );
  return (
    <section className="online">
      <strong>{title}</strong>
      <p>
        {t(
          "Sesi server terpisah dari save lokal. Aksi bisa memakai kuota AI.",
          "Server progress is separate. Actions may use AI credits.",
        )}
      </p>
      <button disabled={busy} onClick={refresh}>
        {t("Cek riwayat", "Refresh history")}
      </button>
      {log && <article>{log}</article>}
      <p role="status">{busy ? t("Menunggu…", "Waiting…") : problem}</p>
      {answer && (
        <article className="answer">
          <div className="portrait p3" />
          <b>Sera</b>
          <p>{answer}</p>
          {pin && (
            <button
              disabled={saved}
              onClick={() => {
                pin(answer);
                mark(true);
              }}
            >
              {saved
                ? t("Dicatat", "Pinned")
                : t("Catat di Kronik", "Pin to journal")}
            </button>
          )}
        </article>
      )}
      {actors.length > 0 && (
        <>
          <label>
            {t("Karakter", "Character")}
            <select
              disabled={busy || !!key}
              value={id}
              onChange={(e) => I(e.target.value)}
            >
              {actors.map((a) => (
                <option value={a.character_id} key={a.character_id}>
                  {a.name}
                </option>
              ))}
            </select>
          </label>
          {summary && (
            <button
              disabled={busy || !!key}
              onClick={() => S(summary.slice(0, 1024))}
            >
              {t("Isi dari progres lokal", "Use local progress")}
            </button>
          )}
          <textarea
            rows={3}
            aria-label={t("Konteks", "Context")}
            disabled={busy || !!key}
            maxLength={1024}
            placeholder={t(
              "Situasi saat ini (opsional)",
              "Current scene (optional)",
            )}
            value={scene}
            onChange={(e) => S(e.target.value)}
          />
          <textarea
            disabled={busy || !!key}
            maxLength={4096}
            placeholder={t("Tindakan bebas", "Free action")}
            value={draft}
            onChange={(e) => D(e.target.value)}
          />
          <button
            className="primary"
            disabled={busy || !draft.trim()}
            onClick={send}
          >
            {key
              ? t("Coba dengan ID sama", "Retry same ID")
              : t("Kirim aksi", "Send action")}
          </button>
          {key && !busy && (
            <button
              onClick={() => {
                K("");
                D("");
                P("");
              }}
            >
              {t("Tutup permintaan", "Dismiss request")}
            </button>
          )}
        </>
      )}
    </section>
  );
}
