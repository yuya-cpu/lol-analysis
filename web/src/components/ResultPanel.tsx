import { GameIcon } from "@/components/GameIcon";
import { gameClock, itemImage, percent, positionLabel, rateClass } from "@/lib/format";
import { purchaseSequence } from "@/lib/purchase";
import type { BuildResponse, ChampionStat, MatchBuild, MatchupResponse, RuneStat } from "@/lib/types";

type ResultPanelProps = {
  state: "idle" | "loading" | "ready" | "empty" | "error";
  error: string | null;
  detailsLoading: boolean;
  detailsError: string | null;
  matchup: MatchupResponse | null;
  runes: RuneStat[];
  build: BuildResponse | null;
  matches: MatchBuild[];
  championIcons: Map<string, string>;
  runeImages: Map<number, string>;
  version: string;
};

export function ResultPanel({
  state,
  error,
  detailsLoading,
  detailsError,
  matchup,
  runes,
  build,
  matches,
  championIcons,
  runeImages,
  version,
}: ResultPanelProps) {
  const recommendation = matchup?.recommendation ?? null;
  const records = matchup?.records ?? [];
  const others = records.slice(1);
  const scopedRunes = recommendation
    ? runes.filter((rune) => rune.position === recommendation.position)
    : [];
  const shownRunes = scopedRunes.length > 0 ? scopedRunes : runes;
  const primaryRune = shownRunes[0] ?? null;
  const alternateRunes = shownRunes.slice(1, 3);
  const recentMatches = [...matches].reverse().slice(0, 5);

  return (
    <section className="rounded-xl border border-line bg-surface">
      <div className="border-b border-line px-4 py-3">
        <h2 className="text-sm font-semibold">おすすめ</h2>
      </div>
      <div className="flex flex-col gap-5 p-4">
        {state === "idle" ? (
          <p className="text-sm leading-6 text-muted">
            相手を選ぶと、おすすめのチャンピオン、ルーン、ビルド、購入順を表示します。
          </p>
        ) : null}
        {state === "loading" ? (
          <div className="h-28 animate-pulse rounded-lg bg-surface-2" />
        ) : null}
        {state === "error" && error ? (
          <p role="alert" className="text-sm text-loss">
            {error}
          </p>
        ) : null}
        {state === "empty" ? (
          <p className="text-sm leading-6 text-muted">
            この相手とは、同じポジションの試合がまだありません。
          </p>
        ) : null}
        {state === "ready" && recommendation ? (
          <>
            <RecommendationHero
              recommendation={recommendation}
              icon={championIcons.get(recommendation.champion)}
            />
            {others.length > 0 ? (
              <div>
                <h3 className="mb-2 text-xs font-medium text-muted">ほかの成績</h3>
                <ul className="flex gap-2 overflow-x-auto pb-1">
                  {others.map((record) => (
                    <li
                      key={`${record.champion}-${record.position}`}
                      className="flex w-40 shrink-0 items-center gap-2 rounded-lg bg-surface-2 px-2 py-2"
                    >
                      <GameIcon
                        src={championIcons.get(record.champion)}
                        name={record.champion}
                        size={32}
                      />
                      <div className="min-w-0">
                        <p className="truncate text-xs font-medium">{record.champion}</p>
                        <p className={`text-xs tabular-nums ${rateClass(record.winRate)}`}>
                          {percent(record.winRate)} · {record.games}試合
                        </p>
                      </div>
                    </li>
                  ))}
                </ul>
              </div>
            ) : null}
            <RuneBlock
              primary={primaryRune}
              alternates={alternateRunes}
              loading={detailsLoading}
              failed={detailsError !== null}
              runeImages={runeImages}
            />
            <BuildBlock
              build={build}
              loading={detailsLoading}
              failed={detailsError !== null}
              version={version}
            />
            <PurchaseBlock
              matches={recentMatches}
              hiddenCount={Math.max(0, matches.length - recentMatches.length)}
              loading={detailsLoading}
              failed={detailsError !== null}
              version={version}
            />
            {detailsError ? (
              <p role="alert" className="text-sm text-loss">
                {detailsError}
              </p>
            ) : null}
          </>
        ) : null}
      </div>
    </section>
  );
}

function RecommendationHero({
  recommendation,
  icon,
}: {
  recommendation: ChampionStat;
  icon?: string;
}) {
  const losses = Math.max(0, recommendation.games - recommendation.wins);
  return (
    <div className="flex items-center gap-3 sm:gap-4">
      <GameIcon src={icon} name={recommendation.champion} size={64} />
      <div className="min-w-0 flex-1">
        <p className="text-xs text-accent">おすすめ</p>
        <p className="truncate text-lg font-semibold">{recommendation.champion}</p>
        <p className="text-sm text-muted">
          {positionLabel(recommendation.position)} · {recommendation.wins}勝 {losses}敗
        </p>
      </div>
      <p className={`text-2xl font-semibold tabular-nums sm:text-3xl ${rateClass(recommendation.winRate)}`}>
        {percent(recommendation.winRate)}
      </p>
    </div>
  );
}

function RuneBlock({
  primary,
  alternates,
  loading,
  failed,
  runeImages,
}: {
  primary: RuneStat | null;
  alternates: RuneStat[];
  loading: boolean;
  failed: boolean;
  runeImages: Map<number, string>;
}) {
  return (
    <div>
      <h3 className="mb-2 text-xs font-medium text-muted">ルーン</h3>
      {loading && !primary ? <div className="h-16 animate-pulse rounded-lg bg-surface-2" /> : null}
      {!loading && !failed && !primary ? (
        <p className="text-sm text-muted">ルーンの記録がありません。</p>
      ) : null}
      {primary ? (
        <div className="rounded-lg bg-surface-2 p-3">
          <div className="flex items-center gap-3 overflow-x-auto pb-1">
            <RuneSlot
              src={runeImages.get(primary.keystoneId)}
              name={primary.keystoneName}
              size={40}
            />
            <div className="flex gap-1.5">
              <RuneSlot src={runeImages.get(primary.primaryRune1Id)} name={primary.primaryRune1Name} size={28} />
              <RuneSlot src={runeImages.get(primary.primaryRune2Id)} name={primary.primaryRune2Name} size={28} />
              <RuneSlot src={runeImages.get(primary.primaryRune3Id)} name={primary.primaryRune3Name} size={28} />
            </div>
            <div className="flex gap-1.5">
              <RuneSlot src={runeImages.get(primary.secondaryRune1Id)} name={primary.secondaryRune1Name} size={28} />
              <RuneSlot src={runeImages.get(primary.secondaryRune2Id)} name={primary.secondaryRune2Name} size={28} />
            </div>
            <div className="flex gap-1.5">
              <RuneSlot src={runeImages.get(primary.statPerkOffenseId)} name={primary.statPerkOffenseName} size={22} />
              <RuneSlot src={runeImages.get(primary.statPerkFlexId)} name={primary.statPerkFlexName} size={22} />
              <RuneSlot src={runeImages.get(primary.statPerkDefenseId)} name={primary.statPerkDefenseName} size={22} />
            </div>
          </div>
          <p className="mt-2 text-sm">
            {primary.keystoneName || "キーストーン"}
            <span className="text-muted">
              {" "}
              · {primary.primaryStyleName} / {primary.secondaryStyleName}
            </span>
          </p>
          <p className={`text-xs tabular-nums ${rateClass(winRate(primary.wins, primary.games))}`}>
            {primary.games}試合 · {percent(winRate(primary.wins, primary.games))}
          </p>
          {alternates.length > 0 ? (
            <ul className="mt-2 space-y-1 text-xs text-muted">
              {alternates.map((rune) => (
                <li key={runeKey(rune)}>
                  {rune.keystoneName || "別構成"} · {rune.games}試合 ·{" "}
                  {percent(winRate(rune.wins, rune.games))}
                </li>
              ))}
            </ul>
          ) : null}
        </div>
      ) : null}
    </div>
  );
}

function RuneSlot({ src, name, size }: { src?: string; name: string; size: number }) {
  return <GameIcon src={src} name={name || "ルーン"} size={size} />;
}

function BuildBlock({
  build,
  loading,
  failed,
  version,
}: {
  build: BuildResponse | null;
  loading: boolean;
  failed: boolean;
  version: string;
}) {
  const core = build?.core ?? [];
  const empty = !build?.boots && core.length === 0;
  return (
    <div>
      <h3 className="mb-2 text-xs font-medium text-muted">ビルド</h3>
      {loading && empty ? <div className="h-20 animate-pulse rounded-lg bg-surface-2" /> : null}
      {!loading && !failed && empty ? (
        <p className="text-sm text-muted">終了時のビルドがありません。</p>
      ) : null}
      {!empty ? (
        <div className="flex flex-wrap gap-4">
          {build?.boots ? <ItemStat item={build.boots} version={version} label="靴" /> : null}
          {core.map((item) => (
            <ItemStat key={item.itemId} item={item} version={version} label="コア" />
          ))}
        </div>
      ) : null}
    </div>
  );
}

function ItemStat({
  item,
  version,
  label,
}: {
  item: { itemId: string; name: string; games: number; winRate: number };
  version: string;
  label: string;
}) {
  return (
    <div className="w-24">
      <GameIcon src={itemImage(version, item.itemId)} name={item.name || label} size={40} />
      <p className="mt-1 line-clamp-2 text-xs leading-tight">{item.name || item.itemId}</p>
      <p className={`text-xs tabular-nums ${rateClass(item.winRate)}`}>
        {percent(item.winRate)} · {item.games}試合
      </p>
    </div>
  );
}

function PurchaseBlock({
  matches,
  hiddenCount,
  loading,
  failed,
  version,
}: {
  matches: MatchBuild[];
  hiddenCount: number;
  loading: boolean;
  failed: boolean;
  version: string;
}) {
  return (
    <div>
      <h3 className="mb-2 text-xs font-medium text-muted">購入順</h3>
      {loading && matches.length === 0 ? (
        <div className="h-16 animate-pulse rounded-lg bg-surface-2" />
      ) : null}
      {!loading && !failed && matches.length === 0 ? (
        <p className="text-sm text-muted">購入順の記録がありません。</p>
      ) : null}
      <ul className="space-y-3">
        {matches.map((match) => {
          const purchases = purchaseSequence(match.events);
          return (
            <li key={match.matchId} className="rounded-lg bg-surface-2 p-3">
              <p className="mb-2 text-xs">
                <span className={match.win ? "text-win" : "text-loss"}>
                  {match.win ? "勝利" : "敗北"}
                </span>
                <span className="text-muted"> · {match.matchId}</span>
              </p>
              {purchases.length === 0 ? (
                <p className="text-xs text-muted">購入記録がありません。</p>
              ) : (
                <ul className="flex gap-2 overflow-x-auto pb-1">
                  {purchases.map((event) => (
                    <li key={`${match.matchId}-${event.sequence}`} className="w-12 shrink-0 text-center">
                      <GameIcon
                        src={itemImage(version, event.itemId)}
                        name={event.name || event.itemId}
                        size={36}
                      />
                      <p className="mt-1 text-[10px] text-muted">{gameClock(event.timestamp)}</p>
                    </li>
                  ))}
                </ul>
              )}
            </li>
          );
        })}
      </ul>
      {hiddenCount > 0 ? (
        <p className="mt-2 text-xs text-muted">ほか {hiddenCount} 試合</p>
      ) : null}
    </div>
  );
}

function winRate(wins: number, games: number) {
  if (games <= 0) {
    return 0;
  }
  return wins / games;
}

function runeKey(rune: RuneStat) {
  return [
    rune.position,
    rune.keystoneId,
    rune.primaryRune1Id,
    rune.primaryRune2Id,
    rune.primaryRune3Id,
    rune.secondaryRune1Id,
    rune.secondaryRune2Id,
    rune.statPerkOffenseId,
    rune.statPerkFlexId,
    rune.statPerkDefenseId,
  ].join("-");
}
