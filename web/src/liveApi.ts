export type World = {
  opponents?: string[];
  visitors?: {
    name: string;
    role: string;
    race: string;
    goal: string;
    trait: string;
  }[];
  world: {
    life?: {
      chest?: number;
      partners?: Record<string, string>;
      dissent?: Record<string, number>;
      absent?: Record<string, number>;
      squad?: Record<
        string,
        {
          hp: number;
          max: number;
          ac: number;
          weapon: string;
          armor?: string;
          offhand?: string;
          charm?: string;
          skill: string;
          order: string;
          pack: Record<string, number>;
          soul: string;
        }
      >;
      speech?: { name: string; text: string };
      milestones?: Record<string, string[]>;
      party: string[] | null;
      log: string[] | null;
      bonds: { a: string; b: string; score: number; mood: string }[] | null;
      exiles: string[] | null;
    };
    council?: {
      treasury: number;
      hunger: number;
      unrest: number;
      enacted: string;
      lobby: string;
      vote_at: number;
      votes:
        { name: string; seat: string; choice: string; reason: string }[] | null;
      chair: string;
      deadlock: boolean;
      pacts: { a: string; b: string; trust: number }[] | null;
    };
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
  difficulty: { stealth: number; persuasion: number; investigation: number };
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
    gift?: boolean;
  }[];
  available?: string[];
  npcs: {
    secret?: string;
    seat?: string;
    stand?: string;
    news?: { tick: number; source: string; outcome: string; impact: number };
    name: string;
    memory?: string;
    disposition: number;
  }[];
  fight?: {
    dynamic?: boolean;
    foes?: { name: string; hp: number; max: number }[];
    phase: string;
    monster: boolean;
    companion?: boolean;
    initiative?: number[];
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
