import type { RankingRow, WeeklySheriff } from '../types'

export interface RankedRow extends RankingRow {
  /** Posição no ranking; null para quem não atingiu o mínimo de partidas. */
  position: number | null
}

/**
 * Ordena o ranking semanal: primeiro quem pontua, por pontuação descendente
 * (empate: mais partidas); depois quem não atingiu o mínimo, por partidas.
 */
export function rankPlayers(rows: RankingRow[]): RankedRow[] {
  const scored = rows
    .filter((r) => r.score !== null)
    .sort((a, b) => (b.score ?? 0) - (a.score ?? 0) || b.matches - a.matches || a.nickname.localeCompare(b.nickname))
  const unscored = rows
    .filter((r) => r.score === null)
    .sort((a, b) => b.matches - a.matches || a.nickname.localeCompare(b.nickname))
  return [
    ...scored.map((r, i) => ({ ...r, position: i + 1 })),
    ...unscored.map((r) => ({ ...r, position: null })),
  ]
}

/** As n melhores pontuações de sempre, descendente (empate: semana mais recente). */
export function topScores(sheriffs: WeeklySheriff[], n = 5): WeeklySheriff[] {
  return [...sheriffs]
    .sort((a, b) => b.score - a.score || b.week_start.localeCompare(a.week_start))
    .slice(0, n)
}

export interface TitleCount {
  nickname: string
  titles: number
  bestScore: number
}

/**
 * Os n jogadores com mais títulos, descendente. Empate: maior pontuação
 * semanal de cada um.
 */
export function topTitles(sheriffs: WeeklySheriff[], n = 3): TitleCount[] {
  const byNick = new Map<string, TitleCount>()
  for (const s of sheriffs) {
    const t = byNick.get(s.nickname) ?? { nickname: s.nickname, titles: 0, bestScore: 0 }
    t.titles += 1
    t.bestScore = Math.max(t.bestScore, s.score)
    byNick.set(s.nickname, t)
  }
  return [...byNick.values()]
    .sort((a, b) => b.titles - a.titles || b.bestScore - a.bestScore || a.nickname.localeCompare(b.nickname))
    .slice(0, n)
}
