"use client";

import { useMemo, useState, type FormEvent } from "react";

import { GameIcon } from "@/components/GameIcon";
import type { CatalogChampion } from "@/lib/types";

type OpponentPickerProps = {
  champions: CatalogChampion[];
  selectedName: string | null;
  disabled: boolean;
  catalogMissing: boolean;
  onSelect: (champion: CatalogChampion) => void;
};

export function OpponentPicker({
  champions,
  selectedName,
  disabled,
  catalogMissing,
  onSelect,
}: OpponentPickerProps) {
  const [query, setQuery] = useState("");
  const filtered = useMemo(() => {
    const needle = query.trim().toLocaleLowerCase("ja");
    if (!needle) {
      return champions;
    }
    return champions.filter((champion) =>
      champion.name.toLocaleLowerCase("ja").includes(needle),
    );
  }, [champions, query]);

  function submitQuery(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const needle = query.trim();
    const exact = champions.find((champion) => champion.name === needle);
    if (exact) {
      onSelect(exact);
      return;
    }
    if (filtered.length === 1) {
      const only = filtered[0];
      if (only) {
        onSelect(only);
      }
      return;
    }
    if (needle && champions.length === 0) {
      onSelect({ id: needle, name: needle, image: "" });
    }
  }

  return (
    <section className="rounded-xl border border-line bg-surface">
      <div className="border-b border-line px-4 py-3">
        <h2 className="text-sm font-semibold">相手チャンピオン</h2>
      </div>
      <form onSubmit={submitQuery} className="flex flex-col gap-3 p-4">
        <label className="sr-only" htmlFor="opponent-query">
          相手チャンピオン名
        </label>
        <input
          id="opponent-query"
          value={query}
          disabled={disabled}
          onChange={(event) => setQuery(event.target.value)}
          placeholder={disabled ? "先にRiot IDを検索してください" : "チャンピオン名で探す"}
          className="h-11 w-full rounded-lg border border-line bg-surface-2 px-3 text-base outline-none placeholder:text-muted focus:border-accent disabled:opacity-60"
        />
        {catalogMissing ? (
          <p className="text-sm leading-6 text-muted">
            チャンピオン一覧を取得できませんでした。名前を入力してEnterで検索できます。
          </p>
        ) : null}
        {disabled ? (
          <p className="text-sm leading-6 text-muted">検索後に、相手を選んでください。</p>
        ) : null}
        {!disabled && filtered.length === 0 ? (
          <p className="text-sm text-muted">一致するチャンピオンがありません。</p>
        ) : null}
        {!disabled && filtered.length > 0 ? (
          <div className="max-h-64 overflow-y-auto pr-1">
            <ul className="grid grid-cols-4 gap-1 sm:grid-cols-6 lg:grid-cols-8">
              {filtered.map((champion) => {
                const selected = champion.name === selectedName;
                return (
                  <li key={champion.id}>
                    <button
                      type="button"
                      aria-pressed={selected}
                      onClick={() => onSelect(champion)}
                      className={`flex w-full flex-col items-center gap-1 rounded-lg px-1 py-1.5 text-center ${
                        selected ? "bg-accent/15 ring-1 ring-accent" : "hover:bg-surface-2"
                      }`}
                    >
                      <GameIcon src={champion.image} name={champion.name} size={40} />
                      <span className="line-clamp-2 w-full text-[11px] leading-tight">
                        {champion.name}
                      </span>
                    </button>
                  </li>
                );
              })}
            </ul>
          </div>
        ) : null}
      </form>
    </section>
  );
}
