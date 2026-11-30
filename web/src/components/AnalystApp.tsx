"use client";

import { useMemo, useRef, useState, type FormEvent } from "react";

import { OpponentPicker } from "@/components/OpponentPicker";
import { PoolPanel } from "@/components/PoolPanel";
import { ResultPanel } from "@/components/ResultPanel";
import {
  getMatchup,
  getMatchupBuild,
  getMatchupItems,
  getMatchupRunes,
  getPool,
  importCount,
  isAbort,
  saveRecentMatches,
} from "@/lib/api";
import { parseRiotId } from "@/lib/format";
import type {
  BuildResponse,
  Catalog,
  CatalogChampion,
  ChampionStat,
  MatchBuild,
  PlayerQuery,
  RuneStat,
  MatchupResponse,
} from "@/lib/types";

type AnalystAppProps = {
  catalog: Catalog | null;
};

type AnalysisState = "idle" | "loading" | "ready" | "empty" | "error";

export function AnalystApp({ catalog }: AnalystAppProps) {
  const [riotId, setRiotId] = useState("");
  const [player, setPlayer] = useState<PlayerQuery | null>(null);
  const [pool, setPool] = useState<ChampionStat[]>([]);
  const [poolState, setPoolState] = useState<"idle" | "loading" | "ready">("idle");
  const [searching, setSearching] = useState(false);
  const [importing, setImporting] = useState(false);
  const [notice, setNotice] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [opponent, setOpponent] = useState<CatalogChampion | null>(null);
  const [matchup, setMatchup] = useState<MatchupResponse | null>(null);
  const [runes, setRunes] = useState<RuneStat[]>([]);
  const [build, setBuild] = useState<BuildResponse | null>(null);
  const [matches, setMatches] = useState<MatchBuild[]>([]);
  const [analysisState, setAnalysisState] = useState<AnalysisState>("idle");
  const [analysisError, setAnalysisError] = useState<string | null>(null);
  const [detailsLoading, setDetailsLoading] = useState(false);
  const [detailsError, setDetailsError] = useState<string | null>(null);
  const analysisAbort = useRef<AbortController | null>(null);

  const championIcons = useMemo(() => {
    const icons = new Map<string, string>();
    for (const champion of catalog?.champions ?? []) {
      icons.set(champion.name, champion.image);
    }
    return icons;
  }, [catalog]);

  const runeImages = useMemo(() => {
    const images = new Map<number, string>();
    for (const rune of catalog?.runes ?? []) {
      images.set(rune.id, rune.image);
    }
    return images;
  }, [catalog]);

  function resetAnalysis() {
    analysisAbort.current?.abort();
    analysisAbort.current = null;
    setOpponent(null);
    setMatchup(null);
    setRunes([]);
    setBuild(null);
    setMatches([]);
    setAnalysisState("idle");
    setAnalysisError(null);
    setDetailsLoading(false);
    setDetailsError(null);
  }

  async function onSearch(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const parsed = parseRiotId(riotId);
    if (!parsed) {
      setError("ゲーム名#タグ の形で入力してください。");
      return;
    }

    setSearching(true);
    setError(null);
    setNotice(null);
    setPoolState("loading");
    resetAnalysis();
    try {
      const response = await getPool(parsed);
      setPlayer({ gameName: response.gameName, tagLine: response.tagLine });
      setRiotId(`${response.gameName}#${response.tagLine}`);
      setPool(response.pool ?? []);
      setPoolState("ready");
    } catch (caught) {
      setPlayer(null);
      setPool([]);
      setPoolState("idle");
      setError(caught instanceof Error ? caught.message : "取得に失敗しました");
    } finally {
      setSearching(false);
    }
  }

  async function onImport() {
    if (!player) {
      return;
    }
    setImporting(true);
    setError(null);
    setNotice(null);
    resetAnalysis();
    try {
      const saved = await saveRecentMatches(player);
      const created = (saved.results ?? []).filter((result) => result.created).length;
      const response = await getPool(player);
      setPool(response.pool ?? []);
      setPoolState("ready");
      setNotice(
        created > 0
          ? `${created}件の試合を新しく保存しました。`
          : "新しい試合はありませんでした。",
      );
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : "試合を保存できませんでした");
    } finally {
      setImporting(false);
    }
  }

  async function onSelectOpponent(champion: CatalogChampion) {
    if (!player || importing) {
      return;
    }
    analysisAbort.current?.abort();
    const controller = new AbortController();
    analysisAbort.current = controller;
    setOpponent(champion);
    setMatchup(null);
    setRunes([]);
    setBuild(null);
    setMatches([]);
    setAnalysisError(null);
    setDetailsError(null);
    setDetailsLoading(false);
    setAnalysisState("loading");
    let receivedMatchup = false;

    try {
      const nextMatchup = await getMatchup(player, champion.name, controller.signal);
      if (controller.signal.aborted) {
        return;
      }
      setMatchup(nextMatchup);
      receivedMatchup = true;
      const recommendation = nextMatchup.recommendation;
      if (!recommendation) {
        setAnalysisState("empty");
        return;
      }
      setAnalysisState("ready");
      setDetailsLoading(true);
      const [runeResponse, buildResponse, itemResponse] = await Promise.all([
        getMatchupRunes(player, nextMatchup.opponent, recommendation.champion, controller.signal),
        getMatchupBuild(
          player,
          nextMatchup.opponent,
          recommendation.champion,
          recommendation.position,
          controller.signal,
        ),
        getMatchupItems(player, nextMatchup.opponent, recommendation.champion, controller.signal),
      ]);
      if (controller.signal.aborted) {
        return;
      }
      setRunes(runeResponse.runes ?? []);
      setBuild(buildResponse);
      setMatches(itemResponse.matches ?? []);
    } catch (caught) {
      if (isAbort(caught)) {
        return;
      }
      if (controller.signal.aborted) {
        return;
      }
      const message = caught instanceof Error ? caught.message : "取得に失敗しました";
      if (receivedMatchup) {
        setDetailsError(message);
      } else {
        setAnalysisState("error");
        setAnalysisError(message);
      }
    } finally {
      if (!controller.signal.aborted) {
        setDetailsLoading(false);
      }
    }
  }

  return (
    <main className="mx-auto flex w-full max-w-6xl flex-col gap-4 px-4 py-4 sm:py-6">
      <section className="rounded-xl border border-line bg-surface p-4">
        <form onSubmit={onSearch} className="flex flex-col gap-2 sm:flex-row">
          <label className="sr-only" htmlFor="riot-id">
            Riot ID
          </label>
          <input
            id="riot-id"
            value={riotId}
            onChange={(event) => setRiotId(event.target.value)}
            placeholder="ゲーム名#タグ"
            autoCapitalize="none"
            autoCorrect="off"
            spellCheck={false}
            className="h-11 w-full rounded-lg border border-line bg-surface-2 px-3 text-base outline-none placeholder:text-muted focus:border-accent sm:flex-1"
          />
          <button
            type="submit"
            disabled={searching || importing}
            className="h-11 rounded-lg bg-accent px-5 text-sm font-medium text-white disabled:opacity-50"
          >
            {searching ? "検索中…" : "検索"}
          </button>
        </form>
        {player ? (
          <div className="mt-3 flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
            <p className="text-sm">
              {player.gameName}
              <span className="text-muted">#{player.tagLine}</span>
            </p>
            <button
              type="button"
              onClick={onImport}
              disabled={importing || searching}
              className="h-10 rounded-lg border border-line bg-surface-2 px-4 text-sm disabled:opacity-50"
            >
              {importing ? "取り込んでいます…" : `直近${importCount}試合を取り込む`}
            </button>
          </div>
        ) : null}
        {importing ? (
          <p className="mt-2 text-sm text-muted">試合数によっては1分ほどかかります。</p>
        ) : null}
        {notice ? <p className="mt-2 text-sm text-muted">{notice}</p> : null}
        {error ? (
          <p role="alert" className="mt-2 text-sm text-loss">
            {error}
          </p>
        ) : null}
      </section>

      <div className="grid items-start gap-4 lg:grid-cols-[320px_minmax(0,1fr)]">
        <PoolPanel pool={pool} state={poolState} icons={championIcons} />
        <div className="flex min-w-0 flex-col gap-4">
          <OpponentPicker
            champions={catalog?.champions ?? []}
            selectedName={opponent?.name ?? null}
            disabled={!player || searching || importing}
            catalogMissing={catalog === null}
            onSelect={onSelectOpponent}
          />
          <ResultPanel
            state={analysisState}
            error={analysisError}
            detailsLoading={detailsLoading}
            detailsError={detailsError}
            matchup={matchup}
            runes={runes}
            build={build}
            matches={matches}
            championIcons={championIcons}
            runeImages={runeImages}
            version={catalog?.version ?? ""}
          />
        </div>
      </div>
    </main>
  );
}
