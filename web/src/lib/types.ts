export type ChampionStat = {
  champion: string;
  position: string;
  games: number;
  wins: number;
  winRate: number;
};

export type PoolResponse = {
  gameName: string;
  tagLine: string;
  pool: ChampionStat[] | null;
};

export type MatchupResponse = {
  gameName: string;
  tagLine: string;
  opponent: string;
  records: ChampionStat[] | null;
  recommendation: ChampionStat | null;
};

export type RuneStat = {
  position: string;
  games: number;
  wins: number;
  primaryStyleId: number;
  secondaryStyleId: number;
  keystoneId: number;
  primaryRune1Id: number;
  primaryRune2Id: number;
  primaryRune3Id: number;
  secondaryRune1Id: number;
  secondaryRune2Id: number;
  statPerkOffenseId: number;
  statPerkFlexId: number;
  statPerkDefenseId: number;
  primaryStyleName: string;
  secondaryStyleName: string;
  keystoneName: string;
  primaryRune1Name: string;
  primaryRune2Name: string;
  primaryRune3Name: string;
  secondaryRune1Name: string;
  secondaryRune2Name: string;
  statPerkOffenseName: string;
  statPerkFlexName: string;
  statPerkDefenseName: string;
};

export type RuneResponse = {
  opponent: string;
  champion: string;
  runes: RuneStat[] | null;
};

export type ItemRecommend = {
  itemId: string;
  name: string;
  games: number;
  wins: number;
  winRate: number;
};

export type BuildResponse = {
  opponent: string;
  champion: string;
  position: string;
  boots: ItemRecommend | null;
  core: ItemRecommend[] | null;
};

export type MatchItemEvent = {
  sequence: number;
  eventType: string;
  itemId: string;
  name: string;
  timestamp: number;
};

export type MatchBuild = {
  matchId: string;
  win: boolean;
  events: MatchItemEvent[] | null;
};

export type ItemsResponse = {
  opponent: string;
  champion: string;
  matches: MatchBuild[] | null;
};

export type SaveResponse = {
  results: { matchId: string; created: boolean }[] | null;
};

export type CatalogChampion = {
  id: string;
  name: string;
  image: string;
};

export type CatalogRune = {
  id: number;
  name: string;
  image: string;
};

export type Catalog = {
  version: string;
  champions: CatalogChampion[];
  runes: CatalogRune[];
};

export type PlayerQuery = {
  gameName: string;
  tagLine: string;
};
