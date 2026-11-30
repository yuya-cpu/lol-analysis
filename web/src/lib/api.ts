import type {
  BuildResponse,
  ItemsResponse,
  MatchupResponse,
  PlayerQuery,
  PoolResponse,
  RuneResponse,
  SaveResponse,
} from "@/lib/types";

export const importCount = 20;

function isErrorBody(value: unknown): value is { error: string } {
  return (
    typeof value === "object" &&
    value !== null &&
    "error" in value &&
    typeof value.error === "string"
  );
}

async function getJson<T>(path: string, init?: RequestInit): Promise<T> {
  let response: Response;
  try {
    response = await fetch(path, init);
  } catch (error) {
    if (isAbort(error)) {
      throw error;
    }
    throw new Error("APIに接続できません");
  }

  let data: unknown = null;
  try {
    data = await response.json();
  } catch (error) {
    if (isAbort(error)) {
      throw error;
    }
    data = null;
  }

  if (!response.ok) {
    if (isErrorBody(data)) {
      throw new Error(data.error);
    }
    if (response.status >= 500) {
      throw new Error("APIに接続できません");
    }
    throw new Error("取得に失敗しました");
  }

  return data as T;
}

export function isAbort(error: unknown) {
  return error instanceof Error && error.name === "AbortError";
}

function playerQuery(player: PlayerQuery, extra?: Record<string, string>) {
  const params = new URLSearchParams({
    gameName: player.gameName,
    tagLine: player.tagLine,
    ...extra,
  });
  return params.toString();
}

export function getPool(player: PlayerQuery, signal?: AbortSignal) {
  return getJson<PoolResponse>(`/backend/analysis/pool?${playerQuery(player)}`, { signal });
}

export function saveRecentMatches(player: PlayerQuery, signal?: AbortSignal) {
  return getJson<SaveResponse>(
    `/backend/riot/matches/save?${playerQuery(player, { count: String(importCount) })}`,
    { method: "POST", signal },
  );
}

export function getMatchup(player: PlayerQuery, opponent: string, signal?: AbortSignal) {
  return getJson<MatchupResponse>(
    `/backend/analysis/matchup?${playerQuery(player, { opponent })}`,
    { signal },
  );
}

export function getMatchupRunes(
  player: PlayerQuery,
  opponent: string,
  champion: string,
  signal?: AbortSignal,
) {
  return getJson<RuneResponse>(
    `/backend/analysis/matchup/runes?${playerQuery(player, { opponent, champion })}`,
    { signal },
  );
}

export function getMatchupItems(
  player: PlayerQuery,
  opponent: string,
  champion: string,
  signal?: AbortSignal,
) {
  return getJson<ItemsResponse>(
    `/backend/analysis/matchup/items?${playerQuery(player, { opponent, champion })}`,
    { signal },
  );
}

export function getMatchupBuild(
  player: PlayerQuery,
  opponent: string,
  champion: string,
  position: string,
  signal?: AbortSignal,
) {
  const extra: Record<string, string> = { opponent, champion };
  if (position) {
    extra.position = position;
  }
  return getJson<BuildResponse>(`/backend/analysis/matchup/build?${playerQuery(player, extra)}`, {
    signal,
  });
}
