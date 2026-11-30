import { GameIcon } from "@/components/GameIcon";
import { percent, positionLabel, rateClass } from "@/lib/format";
import type { ChampionStat } from "@/lib/types";

type PoolPanelProps = {
  pool: ChampionStat[];
  state: "idle" | "loading" | "ready";
  icons: Map<string, string>;
};

export function PoolPanel({ pool, state, icons }: PoolPanelProps) {
  const games = pool.reduce((sum, row) => sum + row.games, 0);

  return (
    <section className="overflow-hidden rounded-xl border border-line bg-surface lg:sticky lg:top-4">
      <div className="flex items-baseline justify-between gap-3 border-b border-line px-4 py-3">
        <h2 className="text-sm font-semibold">チャンピオンプール</h2>
        {state === "ready" && pool.length > 0 ? (
          <p className="text-xs text-muted">{games}試合</p>
        ) : null}
      </div>
      <div className="max-h-80 overflow-y-auto lg:max-h-[calc(100dvh-8.5rem)]">
        {state === "idle" ? (
          <p className="px-4 py-6 text-sm leading-6 text-muted">
            Riot IDを検索すると、保存済みのチャンピオンプールを表示します。
          </p>
        ) : null}
        {state === "loading" ? (
          <p className="px-4 py-6 text-sm text-muted">プールを集計しています。</p>
        ) : null}
        {state === "ready" && pool.length === 0 ? (
          <p className="px-4 py-6 text-sm leading-6 text-muted">
            保存済みの試合がありません。直近20試合を取り込んでください。
          </p>
        ) : null}
        {state === "ready" && pool.length > 0 ? (
          <ul>
            {pool.map((row) => (
              <li
                key={`${row.champion}-${row.position}`}
                className="flex items-center gap-3 border-b border-line/70 px-4 py-2.5 last:border-b-0"
              >
                <GameIcon src={icons.get(row.champion)} name={row.champion} size={36} />
                <div className="min-w-0 flex-1">
                  <p className="truncate text-sm font-medium">{row.champion}</p>
                  <p className="text-xs text-muted">
                    {positionLabel(row.position)} · {row.games}試合
                  </p>
                </div>
                <p className={`text-sm font-semibold tabular-nums ${rateClass(row.winRate)}`}>
                  {percent(row.winRate)}
                </p>
              </li>
            ))}
          </ul>
        ) : null}
      </div>
    </section>
  );
}
