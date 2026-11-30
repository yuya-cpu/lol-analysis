const positions: Record<string, string> = {
  TOP: "トップ",
  JUNGLE: "ジャングル",
  MIDDLE: "ミッド",
  BOTTOM: "ボット",
  UTILITY: "サポート",
};

export function positionLabel(position: string) {
  if (!position) {
    return "不明";
  }
  return positions[position] ?? position;
}

export function percent(rate: number) {
  return `${Math.round(rate * 100)}%`;
}

export function rateClass(rate: number) {
  if (rate > 0.5) {
    return "text-win";
  }
  if (rate < 0.5) {
    return "text-loss";
  }
  return "text-foreground";
}

export function gameClock(timestamp: number) {
  const total = Math.max(0, Math.floor(timestamp / 1000));
  const minutes = Math.floor(total / 60);
  const seconds = total % 60;
  return `${minutes}:${seconds.toString().padStart(2, "0")}`;
}

export function itemImage(version: string, itemId: string) {
  if (!version || !itemId) {
    return "";
  }
  return `https://ddragon.leagueoflegends.com/cdn/${version}/img/item/${itemId}.png`;
}

export function parseRiotId(raw: string): { gameName: string; tagLine: string } | null {
  const value = raw.trim();
  const index = value.lastIndexOf("#");
  if (index <= 0 || index === value.length - 1) {
    return null;
  }
  const gameName = value.slice(0, index).trim();
  const tagLine = value.slice(index + 1).trim();
  if (!gameName || !tagLine) {
    return null;
  }
  return { gameName, tagLine };
}
