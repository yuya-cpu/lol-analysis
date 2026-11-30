import { cacheLife } from "next/cache";

import type { Catalog, CatalogChampion, CatalogRune } from "@/lib/types";

type ChampionFile = {
  data?: Record<
    string,
    {
      id?: string;
      name?: string;
      image?: { full?: string };
    }
  >;
};

type RuneStyle = {
  id?: number;
  name?: string;
  icon?: string;
  slots?: {
    runes?: { id?: number; name?: string; icon?: string }[];
  }[];
};

type PerkFile = {
  id?: number;
  name?: string;
  iconPath?: string;
};

export async function loadGameCatalog(): Promise<Catalog> {
  "use cache";
  cacheLife("hours");

  const version = await loadVersion();
  const [champions, runes] = await Promise.all([
    loadChampions(version),
    loadRunes(version),
  ]);
  return { version, champions, runes };
}

async function loadVersion() {
  const response = await fetch("https://ddragon.leagueoflegends.com/api/versions.json", {
    signal: AbortSignal.timeout(20_000),
  });
  if (!response.ok) {
    throw new Error("チャンピオン一覧を取得できませんでした");
  }
  const versions = (await response.json()) as unknown;
  if (!Array.isArray(versions) || typeof versions[0] !== "string" || versions[0] === "") {
    throw new Error("チャンピオン一覧を取得できませんでした");
  }
  return versions[0];
}

async function loadChampions(version: string) {
  const response = await fetch(
    `https://ddragon.leagueoflegends.com/cdn/${version}/data/ja_JP/champion.json`,
    { signal: AbortSignal.timeout(20_000) },
  );
  if (!response.ok) {
    throw new Error("チャンピオン一覧を取得できませんでした");
  }
  const file = (await response.json()) as ChampionFile;
  const champions: CatalogChampion[] = [];
  for (const champion of Object.values(file.data ?? {})) {
    if (!champion.id || !champion.name || !champion.image?.full) {
      continue;
    }
    champions.push({
      id: champion.id,
      name: champion.name,
      image: `https://ddragon.leagueoflegends.com/cdn/${version}/img/champion/${champion.image.full}`,
    });
  }
  if (champions.length === 0) {
    throw new Error("チャンピオン一覧を取得できませんでした");
  }
  champions.sort((a, b) => a.name.localeCompare(b.name, "ja"));
  return champions;
}

async function loadRunes(version: string) {
  const response = await fetch(
    `https://ddragon.leagueoflegends.com/cdn/${version}/data/ja_JP/runesReforged.json`,
    { signal: AbortSignal.timeout(20_000) },
  );
  if (!response.ok) {
    throw new Error("ルーン一覧を取得できませんでした");
  }
  const styles = (await response.json()) as RuneStyle[];
  const runes: CatalogRune[] = [];
  const seen = new Set<number>();
  const add = (id: number | undefined, name: string | undefined, image: string) => {
    if (!id || !name || !image || seen.has(id)) {
      return;
    }
    seen.add(id);
    runes.push({ id, name, image });
  };

  for (const style of styles) {
    add(style.id, style.name, ddragonRuneImage(style.icon ?? ""));
    for (const slot of style.slots ?? []) {
      for (const rune of slot.runes ?? []) {
        add(rune.id, rune.name, ddragonRuneImage(rune.icon ?? ""));
      }
    }
  }

  try {
    const perkResponse = await fetch(
      "https://raw.communitydragon.org/latest/plugins/rcp-be-lol-game-data/global/ja_jp/v1/perks.json",
      { signal: AbortSignal.timeout(20_000) },
    );
    if (perkResponse.ok) {
      const perks = (await perkResponse.json()) as PerkFile[];
      for (const perk of perks) {
        if (perk.id === undefined || perk.id < 5000 || perk.id >= 6000) {
          continue;
        }
        add(perk.id, perk.name, statPerkImage(perk.iconPath ?? ""));
      }
    }
  } catch {
    return runes;
  }

  return runes;
}

function ddragonRuneImage(icon: string) {
  if (!icon) {
    return "";
  }
  return `https://ddragon.leagueoflegends.com/cdn/img/${icon}`;
}

function statPerkImage(iconPath: string) {
  const prefix = "/lol-game-data/assets/";
  if (!iconPath.startsWith(prefix)) {
    return "";
  }
  return `https://raw.communitydragon.org/latest/plugins/rcp-be-lol-game-data/global/default/${iconPath.slice(prefix.length).toLowerCase()}`;
}
