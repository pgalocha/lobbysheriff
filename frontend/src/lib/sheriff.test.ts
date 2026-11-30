import { describe, expect, it } from 'vitest'
import type { RankingRow, WeeklySheriff } from '../types'
import { rankPlayers, topScores, topTitles } from './sheriff'

function row(nickname: string, score: number | null, matches = 5): RankingRow {
  return { nickname, matches, wins: 0, kd_ratio: 1, adr: 80, headshot_pct: 50, mvps_per_match: 1, score }
}

function win(nickname: string, week_start: string, score: number): WeeklySheriff {
  return { player_id: `id-${nickname}`, nickname, week_start, week_end: week_start, score, matches: 5 }
}

describe('rankPlayers', () => {
  const tests: { name: string; rows: RankingRow[]; want: [string, number | null][] }[] = [
    {
      name: 'ordena por pontuação descendente',
      rows: [row('a', 50), row('b', 80), row('c', 65)],
      want: [['b', 1], ['c', 2], ['a', 3]],
    },
    {
      name: 'empate na pontuação: mais partidas primeiro',
      rows: [row('a', 70, 3), row('b', 70, 6)],
      want: [['b', 1], ['a', 2]],
    },
    {
      name: 'abaixo do mínimo fica no fim, sem posição, por partidas',
      rows: [row('a', null, 0), row('b', 40), row('c', null, 1)],
      want: [['b', 1], ['c', null], ['a', null]],
    },
    { name: 'lista vazia', rows: [], want: [] },
  ]

  for (const tt of tests) {
    it(tt.name, () => {
      expect(rankPlayers(tt.rows).map((r) => [r.nickname, r.position])).toEqual(tt.want)
    })
  }

  it('não altera a lista original', () => {
    const rows = [row('a', 1), row('b', 2)]
    rankPlayers(rows)
    expect(rows.map((r) => r.nickname)).toEqual(['a', 'b'])
  })
})

describe('topScores', () => {
  const history = [
    win('kSHARK', '2026-11-16', 86.4),
    win('NEYL', '2026-11-09', 81.7),
    win('Deadshot7', '2026-11-02', 88.1),
    win('SirElRafa', '2026-10-26', 79.5),
    win('kSHARK', '2026-10-19', 83.0),
    win('NEYL', '2026-10-05', 85.2),
    win('Deadshot7', '2026-09-21', 82.6),
  ]

  it('devolve as 5 melhores pontuações, descendente', () => {
    expect(topScores(history).map((w) => w.score)).toEqual([88.1, 86.4, 85.2, 83.0, 82.6])
  })

  it('empate na pontuação: semana mais recente primeiro', () => {
    const got = topScores([win('a', '2026-01-05', 80), win('b', '2026-02-02', 80)])
    expect(got.map((w) => w.nickname)).toEqual(['b', 'a'])
  })

  it('menos de 5 vencedores devolve todos', () => {
    expect(topScores(history.slice(0, 2))).toHaveLength(2)
  })
})

describe('topTitles', () => {
  const tests: { name: string; history: WeeklySheriff[]; want: [string, number][] }[] = [
    {
      name: 'ordena por número de títulos, descendente',
      history: [win('a', '1', 70), win('b', '2', 70), win('b', '3', 70), win('c', '4', 70), win('c', '5', 70), win('c', '6', 70)],
      want: [['c', 3], ['b', 2], ['a', 1]],
    },
    {
      name: 'empate em títulos: maior pontuação semanal primeiro',
      history: [win('NEYL', '1', 85.2), win('NEYL', '2', 81.7), win('Deadshot7', '3', 88.1), win('Deadshot7', '4', 82.6)],
      want: [['Deadshot7', 2], ['NEYL', 2]],
    },
    {
      name: 'só os 3 primeiros',
      history: [win('a', '1', 1), win('b', '2', 2), win('c', '3', 3), win('d', '4', 4)],
      want: [['d', 1], ['c', 1], ['b', 1]],
    },
    { name: 'sem vencedores', history: [], want: [] },
  ]

  for (const tt of tests) {
    it(tt.name, () => {
      expect(topTitles(tt.history).map((t) => [t.nickname, t.titles])).toEqual(tt.want)
    })
  }
})
