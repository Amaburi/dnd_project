export type World = {
  world: {
    tick: number;
    locals: number;
    watch: number;
    archive: boolean;
    pending:
      { name: string; from: number; due: number; cause: string }[] | null;
    recent:
      | {
          tick: number;
          origin?: number;
          name?: string;
          actor: string;
          kind: string;
          locals: number;
          watch: number;
        }[]
      | null;
  };
  difficulty: { persuasion: number; investigation: number };
  campaign: string;
  title: string;
  session?: string;
  subtitle?: string;
  remaining: number;
  history: string;
  scene?: string;
  exits?: string[];
  actors: {
    id: string;
    name: string;
    hp?: { current: number; maximum: number };
    items: string[];
  }[];
  npcs: { name: string; memory?: string; disposition: number }[];
  fight?: {
    phase: string;
    monster: boolean;
    id: string;
    name: string;
    round: number;
    turn: number;
    actors?: string[];
  };
};
export type Action = {
  tick?: number;
  campaign: string;
  character_id: string;
  session_id: string;
  input: string;
  scene: string;
  key: string;
};
export type Outcome = {
  confirmed?: boolean;
  speaker?: string;
  narration?: string;
  warning?: string;
  clarification?: string;
  awaiting?: boolean;
  tokens?: number;
  cost?: number;
  roll?: { natural: number; total: number };
};
export async function request<T>(
  path: string,
  body?: object,
  key?: string,
): Promise<T> {
  const r = await fetch(path, {
    method: body ? "POST" : "GET",
    headers: {
      "Content-Type": "application/json",
      ...(key ? { "Idempotency-Key": key } : {}),
    },
    body: body ? JSON.stringify(body) : undefined,
    signal: AbortSignal.timeout(body ? 72000 : 20000),
  });
  if (!r.ok) throw r.status;
  return r.json();
}
export function pending(campaign: string) {
  const slot = "ashwoven.pending." + campaign;
  return {
    read(): Action | null {
      return JSON.parse(sessionStorage.getItem(slot) || "null");
    },
    save(a: Action) {
      sessionStorage.setItem(slot, JSON.stringify(a));
    },
    clear(a: Action) {
      if (this.read()?.key === a.key) sessionStorage.removeItem(slot);
    },
  };
}
